-- Skema database WijakStudio (Supabase / PostgreSQL)
-- Tanggal: 19/12/2026
--
-- Keputusan yang dipakai:
-- - Supabase hanya sebagai database. Autentikasi, login, dan fungsi keamanan dibuat sendiri.
-- - Login nanti memakai Supabase SDK untuk Go. Token disimpan sebagai hash di tabel token.
-- - Tabel `chat` tidak dipakai lagi. Pesan disimpan sebagai JSON di `conversation.chat`.
-- - Satu putaran chat: { "user": {chat, time}, "ai": {reply, decision, decision_result_id, research_result_id, result_id, time} }.
--   `ai` boleh null selama belum dijawab AI.
-- - `conversation.project` membedakan percakapan dari proyek mana.
-- - `conversation.chat_context` adalah topik percakapan.
-- - `decision_result_id` di objek `ai` menunjuk hasil sesuai `decision`:
--   coding -> ai_generated_code, research -> ai_research_result, plan -> plan, brainstorming -> brainstorming.
-- - `result_id` di objek `ai` merujuk `ai_result.ai_result_id`. Keduanya boleh null.
-- - `brainstorming` menggantikan `brainstorming_answer`. `process` memakai bentuk putaran yang sama.
-- - `brainstorming` tidak terikat percakapan; rujukan datang dari chat lewat `decision_result_id`.
-- - `is_draft` ada di `ai_generated_code`, bukan di pesan.
-- - `ai_result.version` tidak unik; `code_id` merujuk `ai_generated_code`.
-- - `ai_decision` hanya boleh: plan, research, coding, chat, brainstorming.
-- - Kolom `is_expired` tidak dipakai; masa berlaku ada di `expired_at`.
-- - `account` menyimpan `hashed_password`, bukan password asli.
--
-- Cara pakai di Supabase:
-- 1. Buka dashboard Supabase, lalu SQL Editor.
-- 2. Jalankan seluruh isi file ini sekali.
-- 3. Cek di Table Editor bahwa tabel dan index sudah muncul.
-- 4. Tambahkan aturan RLS terpisah bila perlu. File ini tidak mengatur RLS.
--
-- Catatan: gen_random_uuid() tersedia di PostgreSQL 13 ke atas.
-- Supabase memakai versi baru, jadi aman. Kalau versi lama, jalankan:
--   create extension if not exists pgcrypto;

begin;

-- 1. Akun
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

-- 2. Token: riwayat login dan pemeriksaan sesi
create table token (
    token_id            uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    token_type          varchar(50) not null check (token_type in ('jwt','refresh')),
    token_hash          text not null unique,
    created_at          timestamptz not null default now(),
    expired_at          timestamptz not null,
    is_now_expired      boolean not null default false
);

-- 3. Percakapan (satu baris per topik, pesan disimpan sebagai JSON)
create table conversation (
    conversation_id  uuid primary key default gen_random_uuid(),
    account_id       uuid not null references account(account_id) on delete cascade,
    project          varchar(50) not null,
    chat_context     text not null,
    chat             jsonb not null default '[]'::jsonb,
    created_at       timestamptz not null default now()
);

-- 4. Kode yang dihasilkan AI
create table ai_generated_code (
    generated_code_id   uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    code                text not null,
    project             text not null,
    is_draft            boolean not null default false,
    created_at          timestamptz not null default now()
);

-- 5. Hasil riset AI
create table ai_research_result (
    research_result_id  uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    conclusion          jsonb not null,
    created_at          timestamptz not null default now()
);

-- 6. Plan / langkah kerja
create table plan (
    plan_id          uuid primary key default gen_random_uuid(),
    account_id       uuid not null references account(account_id) on delete cascade,
    planning         text not null,
    created_at       timestamptz not null default now()
);

-- 7. Brainstorming (proses tanya-jawab dan kesimpulannya)
create table brainstorming (
    brainstorming_id            uuid primary key default gen_random_uuid(),
    account_id                  uuid not null references account(account_id) on delete cascade,
    brainstorming_conclusion    text not null,
    process                     jsonb not null default '[]'::jsonb,
    created_at                  timestamptz not null default now()
);

-- 8. Versi karya yang diterapkan user
create table ai_result (
    ai_result_id        uuid primary key default gen_random_uuid(),
    account_id          uuid not null references account(account_id) on delete cascade,
    version             varchar(50) not null,
    code_id             uuid not null references ai_generated_code(generated_code_id) on delete cascade,
    created_at          timestamptz not null default now()
);

-- 9. Indeks pencarian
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
