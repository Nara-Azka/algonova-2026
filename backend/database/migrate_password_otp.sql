-- Jalankan SEKALI di Supabase SQL Editor. Aman untuk data lama: tidak ada kolom lama yang dihapus
-- (hashed_password di account hanya dilonggarkan; hapus manual di langkah 3 setelah backend baru berjalan).
begin;

-- 1. OTP: penghitung kirim ulang pindah ke kolom yang bernama jelas
alter table public.email_otp
    add column if not exists resend_otp_count integer not null default 0,
    add column if not exists resend_otp_since timestamptz;
alter table public.email_otp
    drop column if exists send_count,
    drop column if exists send_since;

-- 2. Tabel password: satu baris per akun
create table public.password (
    password_id          uuid        not null default gen_random_uuid(),
    hashed_password      text        not null,
    reset_password_count integer     not null default 0,
    reset_password_since timestamptz,
    updated_at           timestamptz not null default now(),
    constraint password_pkey primary key (password_id),
    constraint password_reset_count_check check (reset_password_count >= 0)
);
alter table public.password enable row level security;  -- tanpa policy: hanya service_role yang bisa akses

-- 3. Salin password akun lama ke tabel password, lalu hubungkan lewat password_id
alter table public.account add column password_id uuid;
alter table public.password add column tmp_account uuid;
insert into public.password (hashed_password, tmp_account)
    select hashed_password, account_id from public.account;
update public.account a set password_id = p.password_id
    from public.password p where p.tmp_account = a.account_id;
alter table public.password drop column tmp_account;

alter table public.account
    alter column password_id set not null,
    add constraint account_password_id_key unique (password_id),
    add constraint account_password_id_fkey foreign key (password_id) references public.password (password_id);

-- Backend baru tidak lagi menulis hashed_password di account, jadi kolom lama tidak boleh wajib diisi.
alter table public.account alter column hashed_password drop not null;

commit;

-- Kalau API melaporkan PGRST200 (relasi tidak ditemukan), muat ulang skema:
notify pgrst, 'reload schema';

-- LANGKAH TERPISAH (opsional): jalankan nanti, setelah login dan daftar terbukti jalan dengan backend baru.
-- Memastikan tidak ada akun yang belum tersalin:  select count(*) from public.account where password_id is null;  (harus 0)
-- alter table public.account drop column hashed_password;
