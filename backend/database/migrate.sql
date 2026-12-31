-- Migrasi WijakStudio: tabel sudah ada, tetapi isinya berbeda dari skema lama.
-- Tanggal: 19/12/2026
-- Cara pakai: jalankan SEKALI di Supabase SQL Editor.
--
-- PERINGATAN: semua data dan struktur tabel di bawah ini DIHAPUS lalu dibuat ulang.
-- Yang dihapus hanya tabel milik proyek ini (nama di daftar), bukan tabel lain di database.
-- Jalankan hanya kalau isi tabel lama memang tidak perlu dipakai lagi.
--
-- Hasil akhir sama dengan `schema.sql`.

begin;

-- 1. Hapus tabel lama (urutan aman dengan cascade)
drop table if exists chat cascade;
drop table if exists brainstorming_answer cascade;
drop table if exists brainstorming cascade;
drop table if exists ai_result cascade;
drop table if exists ai_generated_code cascade;
drop table if exists ai_research_result cascade;
drop table if exists plan cascade;
drop table if exists token cascade;
drop table if exists conversation cascade;
drop table if exists account cascade;

-- 2. Buat ulang sesuai skema baru

-- 2.1 Akun
create table account (
    account_id          uuid primary key default gen_random_uuid(),
    username            varchar(25) not null unique,
    hashed_password     text not null,
    email             text not null default '',
    failed_login_count  integer not null default 0,
    login_failed_since  timestamptz,
    otp_send_count      integer not null default 0,
    otp_send_since      timestamptz,
    is_verified         boolean not null default false,
    otp_hash            text,
    otp_expires_at      timestamptz,
    otp_attempt_count   integer not null default 0,
    otp_attempt_since   timestamptz,
    created_at          timestamptz not null default now()
);

-- 2.2 Token: riwayat login dan pemeriksaan sesi
create table token (
    token_id            uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    token_type          varchar(50) not null check (token_type in ('jwt','refresh')),
    token_hash          text not null unique,
    created_at          timestamptz not null default now(),
    expired_at          timestamptz not null,
    is_now_expired      boolean not null default false
);

-- 2.3 Percakapan (satu baris per topik, pesan disimpan sebagai JSON)
create table conversation (
    conversation_id  uuid primary key default gen_random_uuid(),
    account_id       uuid not null references account(account_id) on delete cascade,
    project          varchar(50) not null,
    chat_context     text not null,
    chat             jsonb not null default '[]'::jsonb,
    created_at       timestamptz not null default now()
);

-- 2.4 Kode yang dihasilkan AI
create table ai_generated_code (
    generated_code_id   uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    project             text not null,
    code                text not null,
    is_draft            boolean not null default false,
    created_at          timestamptz not null default now()
);

-- 2.5 Hasil riset AI
create table ai_research_result (
    research_result_id  uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    conclusion          jsonb not null,
    created_at          timestamptz not null default now()
);

-- 2.6 Plan / langkah kerja
create table plan (
    plan_id          uuid primary key default gen_random_uuid(),
    account_id       uuid not null references account(account_id) on delete cascade,
    planning         text not null,
    created_at       timestamptz not null default now()
);

-- 2.7 Brainstorming (proses tanya-jawab dan kesimpulannya)
create table brainstorming (
    brainstorming_id            uuid primary key default gen_random_uuid(),
    account_id                  uuid not null references account(account_id) on delete cascade,
    brainstorming_conclusion    text not null,
    process                     jsonb not null default '[]'::jsonb,
    created_at                  timestamptz not null default now()
);

-- 2.8 Versi karya yang diterapkan user
create table ai_result (
    ai_result_id        uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    version             varchar(50) not null,
    code_id             uuid not null references ai_generated_code(generated_code_id) on delete cascade,
    created_at          timestamptz not null default now()
);

-- 2.9 Indeks pencarian
create index token_account_idx on token (account_id);
create index conversation_account_idx on conversation (account_id);
create index conversation_project_idx on conversation (project);
create index ai_generated_code_account_idx on ai_generated_code (account_id);
create index ai_generated_code_project_idx on ai_generated_code (account_id, project, created_at desc);
create index ai_research_result_account_idx on ai_research_result (account_id);
create index plan_account_idx on plan (account_id);
create index brainstorming_account_idx on brainstorming (account_id);
create index ai_result_account_idx on ai_result (account_id);
create index ai_result_code_id_idx on ai_result (code_id);

commit;
