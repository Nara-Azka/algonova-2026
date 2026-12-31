-- Semua migrasi WijakStudio. Aman dijalankan ulang; bagian yang sudah pernah dijalankan dilewati.
begin;

-- 1. Batas AI harian
create table if not exists public.ai_usage_daily (
  account_id uuid not null references public.account (account_id) on delete cascade,
  usage_date date not null,
  chat_count integer not null default 0 check (chat_count >= 0),
  code_count integer not null default 0 check (code_count >= 0),
  primary key (account_id, usage_date)
);

alter table public.ai_usage_daily
  add column if not exists research_count integer not null default 0 check (research_count >= 0);

create or replace function public.take_ai_quota(p_account uuid, p_kind text, p_limit integer)
returns boolean language plpgsql set search_path = '' as $$
declare v_today date := (now() at time zone 'Asia/Jakarta')::date;
begin
  if p_kind not in ('chat', 'code', 'research') then
    raise exception 'jenis kuota tidak dikenal: %', p_kind;
  end if;
  insert into public.ai_usage_daily (account_id, usage_date)
  values (p_account, v_today) on conflict do nothing;
  update public.ai_usage_daily set
    chat_count     = chat_count     + (p_kind = 'chat')::int,
    code_count     = code_count     + (p_kind = 'code')::int,
    research_count = research_count + (p_kind = 'research')::int
  where account_id = p_account and usage_date = v_today
    and case p_kind when 'chat' then chat_count
                    when 'code' then code_count
                    else research_count end < p_limit;
  return found;
end $$;

-- 2. Batas percobaan login
create or replace function public.take_login_attempt(p_account uuid, p_limit integer)
returns boolean language plpgsql set search_path = '' as $$
begin
  update public.account set
    failed_login_count = case when login_failed_since > now() - interval '1 hour'
                              then failed_login_count + 1 else 1 end,
    login_failed_since = case when login_failed_since > now() - interval '1 hour'
                              then login_failed_since else now() end
  where account_id = p_account
    and (login_failed_since is null
         or login_failed_since <= now() - interval '1 hour'
         or failed_login_count < p_limit);
  return found;
end $$;

-- 3. Tabel project
create table if not exists public.project (
  project_id      uuid not null default gen_random_uuid() constraint project_pkey primary key,
  account_id      uuid not null references public.account (account_id) on delete cascade,
  project_name    text not null,
  title           text not null,
  conversation_id uuid not null unique references public.conversation (conversation_id) on delete cascade,
  current_code_id uuid references public.ai_generated_code (generated_code_id) on delete set null,
  created_at      timestamptz not null default now()
);
create index if not exists project_account_idx on public.project (account_id);

alter table public.ai_generated_code
  add column if not exists project_id uuid references public.project (project_id) on delete cascade;
create index if not exists ai_generated_code_project_id_idx
  on public.ai_generated_code (project_id, created_at desc);

-- 4. Pindahkan data lama, lalu hapus kolom project (dilewati kalau sudah pernah)
do $$
declare v_names text;
begin
  if not exists (select 1 from information_schema.columns
                 where table_schema = 'public' and table_name = 'conversation'
                   and column_name = 'project') then
    return;
  end if;

  lock table public.conversation, public.ai_generated_code in access exclusive mode;

  select string_agg(distinct d.project, ', ') into v_names
  from (select account_id, project from public.conversation
        group by account_id, project having count(*) > 1) d
  join public.ai_generated_code g on g.account_id = d.account_id and g.project = d.project;
  if v_names is not null then
    raise exception 'Nama project kembar yang punya kode: %. Ganti salah satu namanya di tabel conversation, lalu ulangi.', v_names;
  end if;

  insert into public.project (project_id, account_id, project_name, title, conversation_id, created_at)
  select conversation_id, account_id, project, chat_context, conversation_id, created_at
  from public.conversation;

  update public.ai_generated_code g set project_id = p.project_id
  from public.project p
  where p.account_id = g.account_id and p.project_name = g.project;

  update public.project p set current_code_id = c.generated_code_id
  from (select distinct on (project_id) project_id, generated_code_id
        from public.ai_generated_code
        where project_id is not null and not is_draft
        order by project_id, created_at desc) c
  where c.project_id = p.project_id;

  alter table public.conversation drop column project;
  alter table public.ai_generated_code drop column project;
end $$;

-- 5. Tabel token: kolom purpose (login, verify, reset), dan sesi reset password masuk ke sini
alter table public.token add column if not exists verified_at timestamptz;
alter table public.token add column if not exists purpose text;
alter table public.token drop constraint if exists token_token_type_check;
alter table public.token drop constraint if exists token_purpose_check;

do $$ begin
  if to_regclass('public.password_reset_session') is not null then
    insert into public.token (token_id, account_id, token_type, purpose, token_hash, created_at, expired_at, verified_at, is_now_expired)
    select reset_session_id, account_id, 'jwt', 'reset', token_hash, created_at, expires_at, verified_at, consumed_at is not null
    from public.password_reset_session;
    drop table public.password_reset_session;
  end if;
end $$;

-- Token lama: sesi verifikasi berumur 1 jam, sesi login lebih dari itu.
update public.token set purpose = case
    when token_type = 'reset_password' then 'reset'
    when token_type = 'jwt' and expired_at - created_at < interval '2 hours' then 'verify'
    else 'login' end
where purpose is null;
update public.token set token_type = 'jwt' where token_type = 'reset_password';

alter table public.token alter column purpose set not null;
alter table public.token add constraint token_token_type_check check (token_type in ('jwt', 'refresh'));
alter table public.token add constraint token_purpose_check check (purpose in ('login', 'verify', 'reset'));

-- 6. Tabel email_otp: kolom purpose (verify, reset) dan OTP reset password masuk ke sini.
drop table if exists public.password_reset_otp;
alter table public.email_otp add column if not exists purpose text;
update public.email_otp set purpose = 'verify' where purpose is null;
alter table public.email_otp alter column purpose set not null;
alter table public.email_otp drop constraint if exists email_otp_purpose_check;
alter table public.email_otp add constraint email_otp_purpose_check check (purpose in ('verify', 'reset'));
delete from public.email_otp where account is null;
alter table public.email_otp alter column account set not null;
alter table public.email_otp drop constraint if exists email_otp_account_key;
create unique index if not exists email_otp_account_purpose_idx on public.email_otp (account, purpose);
drop index if exists public.email_otp_reset_email_idx;

-- 7. Hanya backend (service_role) yang boleh mengakses
alter table public.ai_usage_daily enable row level security;
alter table public.project enable row level security;
revoke all on public.ai_usage_daily, public.project from public, anon, authenticated;
grant select, insert, update, delete on public.ai_usage_daily, public.project to service_role;
revoke all on function public.take_ai_quota(uuid, text, integer),
  public.take_login_attempt(uuid, integer) from public, anon, authenticated;
grant execute on function public.take_ai_quota(uuid, text, integer),
  public.take_login_attempt(uuid, integer) to service_role;

commit;

notify pgrst, 'reload schema';

select (select count(*) from public.project) as jumlah_project,
       (select count(*) from public.ai_generated_code where project_id is not null) as kode_terhubung,
       (select count(*) from public.ai_generated_code where project_id is null) as kode_tanpa_project;
