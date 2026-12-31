# Kontrak / Aturan Kerja

Dibuat: 30/12/2026 - 17:41
Penjelasan perubahan: Semua cookie login dan reset memakai `Secure`. Untuk tes lewat HTTP (misalnya IP jaringan lokal), isi `COOKIE_SECURE=false` di `backend/.env`.

31/12/2026 - 16:13
Penjelasan perubahan: Email OTP dikirim lewat API Brevo (HTTPS), bukan SMTP. Variabel: `BREVO_API_KEY` dan `MAIL_FROM` (pengirim terverifikasi di Brevo). `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` tidak dipakai lagi.

31/12/2026 - 07:29
Penjelasan perubahan: `backend/data/store.json` dan `backend/cmd/data/store.json` tidak dipakai lagi karena data disimpan di Supabase. Keduanya boleh dihapus.

30/12/2026 - 14:54
Penjelasan perubahan: Menambah tombol "Buang Draft" (dengan konfirmasi) di samping "Simpan ke Project".

15/12/2026 - 19:31

## ATURAN KERAS & MUTLAK
1. Baca semua file secara lengkap, lalu pahami. Agar hasil dari kode buatan mu semakin akurat dan citra Buffy semakin baik 😊

## Peran
1. Buffy bertindak sebagai directory architect, frontend developer, dan backend developer.
2. Proyek ini punya dua folder: `frontend/` dan `backend/`.
3. Kerja aktif di `frontend/` dan `backend/`. Backend memakai Go untuk logika AI (masih tiruan), penyimpanan, dan validasi.
4. Menjelaskan mekanisme dari fitur baru yang Buffy buat **dengan detail**, namun bahasa yang tidak terlalu kompleks.

## Membaca proyek
4. Jangan membaca file `.md` saat memeriksa proyek. Pengecualian: `readme.md` ini boleh ditulis dan dirawat.
5. Sebelum mulai, baca isi folder proyek dan periksa apakah ada perubahan.

## Skills
16. Sebelum mengerjakan tugas, buka file skill di `skills/` yang cocok dengan masalah yang dihadapi.
17. File `.md` di dalam `skills/` boleh dibaca karena berisi panduan. Ini pengecualian dari aturan nomor 4.
18. Folder `skills/` hanya dibaca, tidak diubah.
19. Skill yang dipakai untuk proyek ini (16 file, hanya untuk pengembangan proyek):
    - `engineering/`: `engineering-frontend-developer.md`, `engineering-backend-architect.md`, `engineering-software-architect.md`, `engineering-minimal-change-engineer.md`, `engineering-code-reviewer.md`, `engineering-rapid-prototyper.md`, `engineering-codebase-onboarding-engineer.md`, `engineering-git-workflow-master.md`, `engineering-technical-writer.md`.
    - `design/`: `design-ui-designer.md`, `design-ux-architect.md`, `design-ui-finish-gate-reviewer.md`.
    - `testing/`: `testing-accessibility-auditor.md`, `testing-reality-checker.md`, `testing-test-automation-engineer.md`.
    - `security/`: `security-ai-generated-code-auditor.md`.
20. Prinsip dari skill: buat perubahan minimal (hanya yang diminta), jaga aksesibilitas, dan cek kebenaran kode sebelum melapor selesai.

## Menulis kode
6. File kode (`index.html`, `styles.css`, `script.js`) memakai indentasi 4 spasi.
7. HTML, CSS, dan JavaScript dipisah ke file masing-masing.
8. Jaga reabilitas: perilaku lama dipertahankan, kode valid, dan kesalahan dicek sebelum dilaporkan selesai.
9. Jangan menghapus atau mengubah file di luar permintaan. Tanya dulu bila ragu.
10. Jika ada perubahan dari pihak lain (bukan dari Buffy), laporkan.
21. Backend Go dipisah ke tiga folder: `backend/cmd/` untuk server dan rute, `backend/functions/` hanya berisi deklarasi fungsi, dan `backend/types/` hanya berisi deklarasi tipe.
22. AI di backend masih tiruan (balasan otomatis dan template). Ganti dengan AI sungguhan nanti.
23. Data aplikasi disimpan di Supabase. Proses AI yang sedang berjalan hanya ada di RAM server.

## Pencatatan versi
1. Diubah tiap 1 minggu sekali
2. Format MAJOR.MINOR.PATCH

## Pencatatan perubahan
11. Setiap perubahan dicatat dan dijelaskan dengan format:

    tanggal/bulan/tahun - jam:menit
    Penjelasan perubahan: ...

    Contoh:
    12/12/23 - 19:09
    Penjelasan perubahan: Mengubah nama dari file `index.html` menjadi `idx.html`

    **HANYA CONTOH!**

12. Setelah selesai menjalankan permintaan atau membaca file:
    - Jika ADA perubahan, tulis catatannya ke `readme.md`.
    - Jika TIDAK ADA perubahan, `readme.md` tidak disentuh.
13. Setiap perubahan dari Buffy dicatat juga di jawaban akhir.

## Komunikasi
14. Jawab dengan bahasa yang dipakai pengguna (Indonesia), singkat dan langsung.
15. Laporkan hanya apa yang benar-benar dicek. Jika belum diuji di browser, katakan belum diuji.

## Riwayat Perubahan
---
30/12/2026 - 12:45
Penjelasan perubahan: Draf tidak hilang saat ganti chat (konfirmasi buang draft dihapus) dan setelah server restart (draf terbaru `is_draft = true` dibaca lagi saat daftar proyek dimuat). AI di chat lain tetap bekerja saat pindah chat.

29/12/2026 - 05:27
Penjelasan perubahan: Draf langsung tampil di Preview; "Lakukan" menjadi "Simpan ke Project"; revisi melanjutkan draf. Menu ⋯ Project mendapat Riwayat versi ("Kembali ke versi ini"), Lihat Source Code, dan Ekspor kode (`GET /api/projects/{id}/versions/{n}`). Fitur edit (`/layout`), menu ⋯ dan tombol ▸ di Preview dihapus. Balasan setuju singkat ("iya", "oke", dst.) langsung diterima; semua jenis rencana menunggu persetujuan; karya baru wajib punya tema, warna utama, dan mekanisme utama. Jika semua model menjawab 503, chat menampilkan pesan terlalu banyak permintaan.

29/12/2026 - 04:56
Penjelasan perubahan: Menambah model cadangan Gemini (`backend/functions/ai/fallback.go`). Pindah model saat 404, 408, 429, 5xx, lewat 90 detik, gangguan jaringan, atau balasan kosong; tidak pindah saat 400/401/403 atau Stop. Isi di `backend/.env`:

```
COORDINATOR_MODEL=gemini-3.8-flash
COORDINATOR_FALLBACK_MODELS=gemini-3.6-flash,gemini-3.5-flash-lite,gemini-3.1-flash-lite,gemini-helium,gemini-4-hydrogen
CODE_SPECIALIST_MODEL=gemini-helium
CODE_SPECIALIST_FALLBACK_MODELS=gemini-4-hydrogen,gemini-3.8-flash,gemini-3.6-flash,gemini-3.5-flash-lite,gemini-3.1-flash-lite
```

29/12/2026 - 15:48
Penjelasan perubahan: Pulihkan versi hanya mengarahkan project ke kode versi itu (tanpa versi baru). Menu Review dan panel log dihapus; Riwayat versi pindah ke menu ⋯ Preview. Tombol Kirim menjadi kotak penghenti saat AI bekerja. Tampilan Project hanya menampilkan hasil kode. Tombol fokus berubah jadi ✕ saat aktif; `#pbar` hilang saat fokus, header ikut hilang saat fokus Preview. Tombol Tutup Settings disembunyikan di desktop.

29/12/2026 - 09:19
Penjelasan perubahan: Email masuk ke JWT `session` dan `refresh`; `GET /api/settings` membaca username dan email dari token. Saat halaman dibuka tampil "loading..." beranimasi; proyek dan pengaturan dimuat bersamaan, dan isi Settings ditulis ke HTML tersembunyi (`#setStore`) sehingga langsung tampil saat dibuka. Pemakaian harian diperbarui setelah chat. Setelah backend baru jalan, jalankan sekali di Supabase: `update public.token set is_now_expired = true where purpose = 'login';` agar semua pengguna login ulang.

28/12/2026 - 20:37
Penjelasan perubahan: Server mengirim `Cache-Control: no-cache` untuk file frontend supaya browser tidak memakai `script.js` atau `styles.css` lama setelah diperbarui.

28/12/2026 - 19:48
Penjelasan perubahan: Tata letak Settings dirapikan: judul tiap bagian di luar, isinya di dalam kotak terpisah.

28/12/2026 - 19:21
Penjelasan perubahan: Halaman Settings baru dengan tab Akun, Tampilan, dan AI. Pengaturan disimpan di tabel `account_settings` (tidak perlu SQL baru). Rute: `GET`/`PATCH /api/settings`, `POST /api/settings/reset`, `POST /api/account/password`, `POST /api/account/delete`; menggantikan `/api/settings/account` dan `/api/settings/ai`. Nama panggilan, instruksi khusus, mode riset, dan pilihan penjelasan kini dipakai AI.

28/12/2026 - 15:38
Penjelasan perubahan: Menambah fitur lupa password. Tautan "Lupa Password" di halaman login, halaman baru `frontend/authentication/reset-password/`, dan halaman `auth/otp/` kini melayani dua tujuan. Backend: `account/reset.go`, `session/reset.go`, `otp/shared.go`; rute `POST /api/password/forgot`, `GET` dan `POST /api/password/reset`. OTP reset disimpan di `email_otp`; kolom `purpose` ditambahkan di `email_otp` (`verify`, `reset`) dan `token` (`login`, `verify`, `reset`), lihat `migrate_semua.sql`.

28/12/2026 - 15:23
Penjelasan perubahan: Menambah batas 25 riset per hari per akun (`TakeResearchQuota`). Sesi reset password digabung ke tabel `token` dengan `purpose = 'reset'` dan kolom baru `verified_at`; tabel `password_reset_session` dihapus. Semua migrasi disatukan di `backend/database/migrate_semua.sql`. Fitur reset password sendiri belum dibuat.

28/12/2026 - 15:08
Penjelasan perubahan: Percobaan login kini dihitung sebelum password diperiksa lewat fungsi database `take_login_attempt`, sehingga tebakan bersamaan tidak bisa melewati batas 5 kali per jam. Wajib menjalankan `backend/database/migrate_semua.sql` sebelum backend baru dipakai.

28/12/2026 - 12:44
Penjelasan perubahan: Menambah tabel `project` (nama, judul, `conversation_id`, `current_code_id`) dan kolom `project_id` di `ai_generated_code`. Kolom teks `project` di `conversation` dan `ai_generated_code` dihapus lewat `backend/database/migrate_semua.sql`. Backend mencari kode dan versi lewat `project_id`; hapus proyek ikut menghapus kode, versi, rencana, dan riset; ganti judul Chat kini tersimpan di database. Fungsi database project ada di `database/project.go`.

28/12/2026 - 12:18
Penjelasan perubahan: (1) Iframe Preview memakai `sandbox` tanpa `allow-same-origin`; mode Edit kini lewat `postMessage`, dan `localStorage`/`sessionStorage` di Preview diganti penyimpanan sementara. (2) Balasan 42501 dari Supabase kini diperlakukan sebagai error di `database/client.go` dan `session/lookup.go`. (3) Batas harian per akun: 50 chat dan 10 pembuatan kode (`database/usage.go`, `chat/chat.go`). Wajib menjalankan `backend/database/migrate_semua.sql` sebelum backend baru dipakai.

21/12/2026 - 15:32
Penjelasan perubahan: Menambahkan kategori Settings Akun, Theme, dan Pengaturan AI; Akun menampilkan username sesi, Theme menyediakan pilihan perangkat/terang/gelap yang disimpan lokal, dan Pengaturan AI menampilkan nama model serta provider tanpa API key. Menghapus pilihan `select#mode`.

21/12/2026 - 15:12
Penjelasan perubahan: Menggabungkan peran Coder dan Code Checker menjadi Code Specialist. Prompt Code Specialist meminta model membuat sekaligus memeriksa kode; validasi HTML dasar tetap dijalankan backend, lalu Coordinator melakukan review kesesuaian. Mengganti process bubble, fungsi, nama file, dan variabel konfigurasi ke `CODE_SPECIALIST_*`, dengan fallback variabel `CODER_*` lama.

21/12/2026 - 14:35
Penjelasan perubahan: Mengganti pencarian Researcher dari Gemini Google Search ke Tavily Search. Researcher mengirim query ke Tavily tanpa memakai fitur jawaban AI, lalu meneruskan cuplikan dan URL sumber ke Coordinator untuk dirangkum. Konfigurasi memakai `TAVILY_API_KEY` dari `backend/.env`; API key Tavily belum diisi.

20/12/2026 - 23:17
Penjelasan perubahan: Menghapus deteksi kompleksitas Coordinator berbasis kata kunci dan fallback rencana mock saat LLM gagal. Coordinator kini diminta menilai kebutuhan database/backend/AI dari konteks, serta memilih pendekatan `direct`, `research`, atau `brainstorming` beserta alasannya. Pilihan dicatat pada hasil plan; keputusan percakapan untuk `direct` tetap memakai nilai `plan` yang diterima skema DB. Worker research dan brainstorming belum dijalankan oleh alur aplikasi.

### Versi 1.0.0 - Start: 15/12/26; Until: 22/12/26
---

### 15/12/2026
---
15/12/2026 - 19:14
Penjelasan perubahan: Membuat `frontend/index.html`, `frontend/styles.css`, dan `frontend/script.js` dari pecahan `index.html`. Indentasi 4 spasi, JS dimuat dengan `defer`.

15/12/2026 - 19:15
Penjelasan perubahan: Membuat folder `backend/` dan file kosong `backend/.gitkeep`.

15/12/2026 - 19:31
Penjelasan perubahan: Menulis kontrak/aturan kerja ini ke `readme.md`. Kode frontend tidak diubah.

15/12/2026 - 19:37
Penjelasan perubahan: Menambahkan bagian `#Context` di paling bawah `readme.md` berisi konteks dan detail proyek. Kode frontend tidak diubah.

15/12/2026 - 19:55
Penjelasan perubahan: Mencatat aturan pemakaian `skills/` di kontrak dan menambah konteks `skills/` di `#Context`. Kode frontend tidak diubah.

15/12/2026 - 20:00
Penjelasan perubahan: Mengubah daftar tindak lanjut di `#Context` menjadi daftar bernomor 1, 2, 3. Kode frontend tidak diubah.

15/12/2026 - 20:13
Penjelasan perubahan: Memindahkan gaya inline di HTML buatan JS (form ubah judul, pesan pencarian, isi modal Settings dan riwayat versi) ke kelas CSS baru (`.hint`, `.err`, `.mut`, `.sempty`) di `frontend/styles.css`. `frontend/script.js` lolos `node --check`. Tindak lanjut nomor 3 selesai; nomor 1 dan 2 masih terbuka.

15/12/2026 - 20:14
Penjelasan perubahan: Menambahkan `role="tablist"` dan `role="tab"` pada `#tabs` di `frontend/index.html`, serta mengatur `aria-selected` di `view()` (`frontend/script.js`) agar tab aktif terbaca pembaca layar. `frontend/script.js` lolos `node --check`. Tindak lanjut nomor 2 selesai; nomor 1 masih terbuka.

15/12/2026 - 20:18
Penjelasan perubahan: Memperbaiki fokus modal di `frontend/script.js`: Tab dan Shift+Tab kini berputar di dalam modal selama modal terbuka, dan fokus kembali ke tombol pembuka saat modal ditutup (termasuk tombol pemicu menu popup). Urutan `i.f()` dan menutup `#pop` ditukar agar tombol asal tetap tercatat. `frontend/script.js` lolos `node --check`. Tindak lanjut nomor 1 selesai; semua tindak lanjut selesai.

15/12/2026 - 20:35
Penjelasan perubahan: Memindahkan notifikasi toast (`#nt`) ke kiri bawah, sejajar dengan sidebar di desktop (lebar 227px, atau 179px pada layar 760–1099px). Toast pindah ke kanan bawah layar saat mode fokus (`#app.fo`), saat sidebar ditutup (`#app.noside`), dan di layar di bawah 760px. Hanya `frontend/styles.css` yang diubah; JavaScript tidak diubah. Tampilan belum diuji di browser.

15/12/2026 - 21:47
Penjelasan perubahan: Memindahkan logika AI (masih tiruan), penyimpanan, dan validasi dari `frontend/script.js` ke backend Go. Backend dipecah menjadi `backend/cmd/main.go` (server dan rute), `backend/functions/` (`store.go`, `ai.go`, `validate.go`, `handlers.go`), dan `backend/types/types.go`. Data disimpan ke file JSON `backend/data/store.json`. Di `frontend/script.js`, data awal tiruan, template, balasan AI, validasi judul, dan simpan otomatis tiruan diganti panggilan API `fetch`; tampilan dan interaksi tetap di JS. `go build ./...` dan `node --check frontend/script.js` lolos. API diuji dengan curl (validasi judul, buat/hapus proyek, kirim pesan, balasan AI, Stop, terapkan draft gagal-sekali lalu Retry, error Preview, layout, simpan, buang draft). Tampilan di browser belum diuji.

---
### 16/12/2026
---
16/12/2026 - 20:21
Penjelasan perubahan: Memecah `backend/types/types.go` menjadi `backend/types/project.go` (Chat, Draft, Version, Project, Store, DiskStore), `backend/types/request.go` (MessageRequest, TitleRequest, PreviewErrorRequest), dan `backend/types/response.go` (ProjectResponse, ProjectsResponse, ApplyResponse, SaveResponse, ErrorResponse), lalu menghapus `types.go`. Isi tipe tidak diubah. `go build ./...` dan `go vet ./...` lolos.

16/12/2026 - 20:38
Penjelasan perubahan: Menghapus skill yang tidak relevan di `skills/` dan menyisakan 16 file: 9 di `engineering/`, 3 di `design/`, 3 di `testing/`, 1 di `security/`. Skill tentang fitur AI, pemasaran, keuangan, game, GIS, kesehatan, penjualan, dan file pendukung repo sumber ikut dihapus karena AI hanya dipakai sebagai alat bantu pengembangan proyek. Kode proyek tidak diubah.

17/12/2026 - 22:33
Penjelasan perubahan: Menambah file `backend/functions/prompts.go` berisi tiga fungsi prompt sistem: `CoordinatorPrompt` (Gemma 4 31B, keluaran JSON), `ResearcherPrompt` (Z.ai glm-4.6v-flash, keluaran JSON), dan `CoderPrompt` (Gemini 3.8 Flash, keluaran HTML). Tiap prompt menyebut ketiga peran tim dan memakai penanda `{{...}}` yang nanti diisi backend. Prompt belum dipanggil di kode lain; `MockReply` masih tiruan. `go build ./...` lolos.

17/12/2026 - 22:39
Penjelasan perubahan: Menambah file `backend/.env` berisi kunci API dan nama model: `GEMINI_API_KEY`, `ZAI_API_KEY`, `COORDINATOR_MODEL`, `CODER_MODEL`, `RESEARCHER_MODEL`. Nilai kunci masih contoh dan harus diisi pengguna. Menambah `.env` dan `backend/.env` ke `.gitignore` agar kunci tidak ikut ke git. Kode belum membaca file `.env`; ini baru disiapkan.

---
### 18/12/2026
---

18/12/2026 - 12:40
Penjelasan perubahan: Merancang skema database Supabase (tidak ada file yang dibuat). Menambah tabel `conversation` (conversation_id, account_id, chat_context, created_at). Mengganti `reasking_answer` dengan `brainstorming_answer` (brainstorming_answer_id, account_id, answer, created_at). Mengganti nilai `reasking` dengan `brainstorming` dan menambah dua nilai baru di `ai_decision`: `plan` dan `chat` (total lima: plan, research, coding, chat, brainstorming). Menambah kolom `conversation_id` di tabel `chat` yang boleh kosong. Mengubah `account` menjadi: `account_id` sebagai kunci utama, `username` unik dan tidak kosong, `hashed_password` bukan password asli. Mengubah `ai_result` supaya `version` tidak unik dan `code_id` merujuk `ai_generated_code`. Mengubah `token`: `token_id` sebagai kunci utama, `token_hash` unik, dan `expired_at`; kolom `is_expired` dihapus. Ditambah `is_draft` hanya untuk keputusan `coding`, dan aturan bahwa hanya satu kolom hasil yang terisi sesuai keputusan. Catatan: autentikasi, login, dan fungsi keamanan dibuat sendiri; Supabase hanya dipakai sebagai database. Rencana backend dibatasi untuk register dan login dulu. Keputusan pengguna masih terbuka: isi tabel `token`, apakah `chat_context` di `chat` dihapus, dan apakah login pakai cookie HTTP-only atau token di tabel.

18/12/2026 - 23:02
Penjelasan perubahan: Membuat card pembungkus form di `frontend/register/index.html` dengan `<section class="card">` dan menambahkan gaya card di `frontend/register/styles.css`; menambahkan border dan background color pada tombol submit register (`#submit`) di `frontend/register/styles.css`; membuat halaman login di `frontend/login/` dengan UI serupa halaman register; memindahkan `frontend/register/` dan `frontend/login/` ke `frontend/authentication/`; setelah pemindahan awal menggabungkan semua file dalam satu folder, dipisah kembali menjadi `frontend/authentication/register/` dan `frontend/authentication/login/`; memperbaiki isi halaman register di `frontend/authentication/register/` sesuai struktur halaman register asli dan membuat isi halaman login di `frontend/authentication/login/`; memperbarui link antar halaman (register ke `../login/`, login ke `../register/`).

18/12/2026 - 23:05
Penjelasan perubahan: Membuat endpoint `GET /api/check_session` dan handler `CheckSession` di backend; menambah variabel mock `mockHasSession` dan fungsi `HasSession` di `backend/functions/token.go` untuk percobaan 세션是否存在; menambah redirect otomatis di `frontend/authentication/register/script.js` dan `frontend/authentication/login/script.js` yang menjalankan fetch ke `/api/check_session` sebelum DOMContentLoaded dan mengarah ke halaman utama bila session ada, atau ke halaman login/register bila belum ada; jika fetch gagal, halaman autentikasi tetap tampil.

18/12/2026 - 23:10
Penjelasan perubahan: Membuat middleware `WithSession` di `backend/functions/session.go` dan helper `TokenFromRequest` untuk membaca token dari header `Authorization: Bearer <token>` atau cookie `token`; menambah mock `mockTokenStore`, tipe `mockTokenEntry`, fungsi `ValidateToken`, dan `RefreshToken` di `backend/functions/token.go` untuk prototipe session; menambah fungsi `withStore` di `backend/cmd/main.go` dan memasang `WithSession` ke semua route API kecuali `GET /api/check_session`; middleware ini akan melewatkan request jika token valid, mencoba refresh jika token kadaluwarsa, dan mengembalikan 401 jika tidak ada token valid dan tidak bisa di-refresh.

---
### 19/12/2026
---
19/12/2026 - 15:07
Penjelasan perubahan: Menulis ulang `backend/database/schema.sql` sesuai keputusan baru. Tabel `chat` dan `brainstorming_answer` dihapus; pesan kini disimpan sebagai JSON di `conversation.chat` dengan bentuk `{user: {chat, time}, ai: {reply, decision, decision_result_id, result_id, time}}` ( `ai` boleh null). Menambah kolom `conversation.project` varchar(50) dan `conversation.chat jsonb`. Menambah tabel `brainstorming` (brainstorming_id, account_id, brainstorming_conclusion, process jsonb, created_at). Menambah `is_draft` di `ai_generated_code`. Token dipakai untuk riwayat login dan sesi; login nanti memakai Supabase SDK untuk Go. File SQL belum dijalankan di Supabase.

19/12/2026 - 15:18
Penjelasan perubahan: Menambah `backend/database/migrate.sql` untuk mengubah tabel Supabase yang sudah ada ke skema baru: menghapus tabel `chat`, mengganti nama `brainstorming_answer` jadi `brainstorming` (kolom dan index ikut diganti nama, tambah kolom `process`), menambah `project` dan `chat` di `conversation`, menambah `is_draft` di `ai_generated_code`. `schema.sql` tidak diubah. SQL belum dijalankan di Supabase.

19/12/2026 - 15:22
Penjelasan perubahan: Menulis ulang `backend/database/migrate.sql`. Karena tabel yang ada dianggap isinya berbeda, migrasi kini menghapus semua tabel proyek (chat, brainstorming_answer, brainstorming, ai_result, ai_generated_code, ai_research_result, plan, token, conversation, account) lalu membuat ulang sesuai `schema.sql`. Data lama hilang. `schema.sql` tidak diubah. SQL belum dijalankan di Supabase.

19/12/2026 - 19:35
Penjelasan perubahan: Perubahan dari pengguna di frontend. `frontend/index.html`: tag `<body>` diberi atribut `hidden`. `frontend/script.js`: seluruh isi dibungkus `window.addEventListener("DOMContentLoaded", ...)`; indentasi diubah dari 2 spasi ke 4 spasi (perilaku lama tetap); ditambah blok `window.addEventListener("load", ...)` yang memanggil `fetch("/api/")`, menyimpan hasilnya di `request` (tidak dipakai), dan karena `next` selalu `false`, halaman utama dialihkan ke `./authentication/login/` setelah 1 detik. `node --check frontend/script.js` lolos. Dua catatan: atribut `hidden` pada `<body>` belum dibuka oleh JS mana pun sehingga halaman utama tetap tersembunyi; alamat `/api/` belum punya rute di backend. Belum diuji di browser.

19/12/2026 - 19:41
Penjelasan perubahan: Perubahan dari pengguna. `frontend/index.html`: atribut `hidden` pada `<body>` dihapus; ditambah `<div id="tolong_perbaiki_tambahin_aria_juga_kalo_cocok">` dengan gaya inline sebagai lapisan putih penutup halaman. `frontend/script.js`: jeda pindah ke halaman login diubah dari 1 detik jadi 3 detik. Perbaikan oleh saya (sesuai nama id): id diganti jadi `boot`, gaya inline dipindah ke `frontend/styles.css` sebagai `#boot` (`position: fixed`, `inset: 0`, `z-index: 200`, latar `var(--bg)`); elemen diberi `aria-hidden="true"` karena hanya lapisan dekoratif dan tidak perlu dibaca pembaca layar; `frontend/script.js` kini menyembunyikan `#boot` dengan `hidden = true` setelah halaman siap. `node --check frontend/script.js` lolos. Tampilan belum dibuka di browser.

19/12/2026 - 22:31
Penjelasan perubahan: Perubahan dari pengguna. `frontend/index.html`: elemen penutup jadi `<div id="boot"></div>` (tanpa `aria-hidden`). `frontend/styles.css`: aturan `#boot` diubah jadi lebar/tinggi penuh layar, `z-index: 99999`, `display: block`, latar `var(--bg)`; `position: fixed` dihapus, sehingga lapisan tidak tetap saat halaman digulir. `frontend/script.js`: seluruh kode dibungkus `DOMContentLoaded`, ditambah blok `load` yang memanggil `fetch("/api/")`, menampilkan `#boot`, dan mengarahkan ke `./authentication/login/` setelah 30 detik; jika `next` benar, menulis `boot.style.display = "hidden"` (nilai tidak valid untuk CSS, jadi lapisan tidak hilang). `node --check frontend/script.js` lolos. Catatan: jeda 30 detik membuat halaman utama hampir tidak bisa dipakai; alamat `/api/` belum ada di backend; `boot.style.display = "hidden"` harusnya `"none"`; `#boot` perlu `position: fixed` agar menutupi seluruh layar termasuk saat digulir; `aria-hidden="true"` tidak lagi ada di elemen. Belum diuji di browser.

19/12/2026 - 22:33
Penjelasan perubahan: Perbaikan setelah error browser `Uncaught ReferenceError: $ is not defined`. Penyebabnya: baris `const $ = (s) => document.querySelector(s);` ikut terhapus saat seluruh kode dibungkus `DOMContentLoaded`. Saya menambahkannya kembali di baris 18 `frontend/script.js`, di dalam `DOMContentLoaded`. `node --check frontend/script.js` lolos. Tampilan belum dibuka di browser.

19/12/2026 - 22:50
Penjelasan perubahan: Perbaikan setelah perubahan pengguna. Pengguna mengganti `$` jadi `selectElement` dan menghapus `esc`; saya menyesuaikan agar kode tetap jalan: `selectElement` diubah dari `querySelectorAll` ke `querySelector` (karena dipakai untuk satu elemen, misalnya `selectElement('#nt').append(d)` dan `.hidden = true`), dan `esc` ditambahkan kembali. `node --check frontend/script.js` lolos. Tampilan belum dibuka di browser.

20/12/2026 - 10:29
Penjelasan perubahan: Migrasi rate limit login dari memori ke Supabase: kolom `registration_ip`, `failed_login_count`, `login_failed_since`, dan `login_failed_ip` ditambahkan ke tabel `account` di `schema.sql` dan `migrate.sql`; tipe `Account` dan helper Supabase diperbarui; `ratelimit.go` kini membaca/menulis hitungan gagal ke Supabase; `LoginAccount` memakai data akun untuk memblokir percobaan; `RegisterAccount` menyimpan IP klien saat akun dibuat. Build dan vet lolos; belum diuji ke Supabase.

20/12/2026 - 10:32
Penjelasan perubahan: Menambah struktur folder di `backend/functions/` dan `backend/types/` agar mirip frontend: `authentication/register/` dan `authentication/login/` (berisi `.gitkeep`). Kode Go tidak dipindah, build tetap lolos.

20/12/2026 - 10:35
Penjelasan perubahan: Melanjutkan pemeriksaan session di `frontend/script.js`: fetch `/api/check_session` dengan `credentials: same-origin`, redirect ke `./authentication/` jika `hasSession` false atau request gagal; boot tetap disembunyikan di `finally`. Semua script JS lolos `node --check`.

20/12/2026 - 11:45
Penjelasan perubahan: Menambahkan kolom `is_now_expired` pada tabel `token` di `schema.sql` dan `migrate.sql`; `types.TokenRecord` dan helper Supabase diperbarui: `createToken`/`updateToken` menyimpan `false`, `findToken` menganggap token tidak valid jika `is_now_expired` true, dan `deactivateTokens` menandai `is_now_expired = true`. Build dan vet lolos.

20/12/2026 - 14:42
Penjelasan perubahan: Menyesuaikan skema rate limit dengan perubahan pengguna: kolom `registration_ip` dan `login_failed_ip` dihapus dari tabel `account`; rate limit login kini hanya memakai `failed_login_count` dan `login_failed_since` (tanpa IP). Ditambah kolom `otp_send_count` dan `otp_send_since` untuk batas pengiriman OTP. `Account` dan helper Supabase diperbarui; `ratelimit.go` menambah `otpBlocked` dan `otpSent`; batas login dan OTP sama-sama 5 per 1 jam. Build dan vet lolos; belum diuji ke Supabase.

20/12/2026 - 15:10
Penjelasan perubahan: Form register ditambah field username terpisah dari email. Login diubah memakai username (bukan email). Backend tetap memakai `RegisterRequest.Username` dan `Email`. `node --check` untuk script register/login lolos.

20/12/2026 - 15:25
Penjelasan perubahan: File server root diubah dari folder login saja menjadi seluruh folder frontend (`*web`). Ditambah mount `/frontend/` agar URL `/frontend/authentication/login/` bisa dibuka. Redirect `/authentication/` diubah ke `/authentication/login/`. Build dan vet lolos.

20/12/2026 - 15:40
Penjelasan perubahan: Default flag `--web` diperbaiki dari `../frontend` menjadi `../../frontend` agar sesuai saat server dijalankan dari `backend/cmd`. Redirect tanpa sesi di `frontend/script.js` diubah ke `./authentication/login/` agar langsung masuk tanpa 404/redirect tambahan. Uji curl: root 200, login 301 ke trailing slash, frontend login 301, auth slash 302 ke login.



## Context

- Nama proyek (sementara): WijakStudio — prototipe UI pembuat karya digital berbasis prompt.
- Bahasa antarmuka: Indonesia. Gaya: minimalis putih dan abu-abu.
- Status: prototipe dengan AI tiruan (mock); backend Go aktif dan menyimpan data ke file JSON.
- Teknologi: HTML, CSS, JavaScript murni di frontend; Go (modul `ai-tool-builder`) di backend dengan pustaka standar. Tanpa framework dan tanpa library pihak ketiga.
- Struktur folder:
    - `frontend/index.html` — struktur halaman, CSS dan JS eksternal, tanpa gaya/skrip inline.
    - `frontend/styles.css` — seluruh gaya, termasuk mode responsif dan `prefers-reduced-motion`.
    - `frontend/script.js` — seluruh logika aplikasi, dimuat dengan `defer`.
    - `backend/go.mod` — modul Go `ai-tool-builder`.
    - `backend/cmd/main.go` — server HTTP, bendera, dan rute API; menyajikan `frontend/`.
    - `backend/functions/` — hanya deklarasi fungsi: `store.go` (data dan file JSON), `ai.go` (AI tiruan dan template), `validate.go` (validasi), `handlers.go` (handler API).
    - `backend/types/` — hanya deklarasi tipe: `project.go` (data proyek dan penyimpanan), `request.go` (isi permintaan API), `response.go` (balasan API).
    - `backend/.gitkeep` — penanda folder.
- Konvensi kode: indentasi 4 spasi; HTML/CSS/JS terpisah; perilaku lama dipertahankan.
- Fitur utama (logika AI, simpan, dan validasi di backend Go; tampilan dan interaksi di `frontend/script.js`):
    - Sidebar proyek dengan dua bagian lipat: "Chat" dan "Hasil". Aksi: Karya baru, buka, ganti nama (maks. 50 karakter, tidak boleh kosong), hapus proyek, menu popup.
    - Mode mobile: sidebar jadi laci dengan overlay, tab Chat/Preview, panel menyesuaikan layar.
    - Chat AI tiruan: balasan otomatis setelah 1,4 detik; pertanyaan dijawab tanpa draft; kata kunci memilih template Kalkulator, Tracker, atau Website; draft menunggu tombol "Lakukan"; ada tombol Stop; mode AI hanya "Otomatis".
    - Tombol "Lakukan" menerapkan draft setelah 1 detik, menaikkan nomor versi, mencatat riwayat versi dan log terminal. Kata "error" memicu kegagalan sekali dengan tombol Retry.
    - Preview memakai iframe bersandbox logika lewat `srcdoc`. Skrip pelindung `GUARD` mengirim pesan error dari iframe ke halaman utama, lalu ditampilkan di panel error dan log terminal.
    - Edit Preview: `designMode` pada iframe, tombol Edit/Selesai/Simpan.
    - Mode fokus Chat/Preview, sembunyikan/tampilkan Preview dengan tombol pegangan, pembagi lebar Chat/Preview yang bisa digeser atau diatur dengan tombol panah.
    - Menu Preview: Lihat Source Code, Review (belum ditentukan), Simpan.
    - Riwayat versi: daftar versi lipat di dalam modal.
    - Pencarian proyek di pojok kanan atas dan modal Settings berisi placeholder.
    - Notifikasi toast (di kiri bawah sejajar sidebar; pindah ke kanan bawah saat mode fokus, sidebar ditutup, atau layar di bawah 760px), banner error inline dengan tombol Retry/Tutup, modal konfirmasi, dan status simpan otomatis (`Saved`, `Saving...`, `Failed, error: tidak ada koneksi`) dengan deteksi status offline/online.
    - Data awal tiruan: proyek "Karya baru" dan proyek "Kalkulator tagihan" (sudah punya kode, versi 1, dan log), dibuat backend saat file data belum ada.
- API backend Go:
    - `GET /api/projects`, `GET /api/projects/{id}`, `POST /api/projects`, `DELETE /api/projects/{id}` — daftar, ambil, buat, dan hapus proyek.
    - `PATCH /api/projects/{id}/title` — ganti judul Chat/Hasil; validasi tidak kosong dan maksimal 50 karakter.`
    - `POST /api/projects/{id}/chat` — simpan pesan pengguna, tunggu 1,4 detik, lalu balasan AI tiruan; tidak membalas jika permintaan dibatalkan (Stop).
    - `POST /api/projects/{id}/stop` — catat pesan dan log penghentian.
    - `POST /api/projects/{id}/apply` — validasi kode, tunggu 1 detik, naikkan versi dan log; draft dengan kata "error" gagal sekali lalu boleh di-Retry.
    - `POST /api/projects/{id}/discard-draft`, `/layout`, `/preview-error`, `/save` — buang draft, catat simpan tata letak, catat error Preview dari `GUARD`, dan simpan data.
- Cara menjalankan: dari folder `backend/`, jalankan `go run ./cmd --web ../frontend`. Server berjalan di `:8080`. Buka `http://localhost:8080`.
- Frontend mengambil data dari API di origin yang sama. `frontend/script.js` tidak lagi memuat data awal tiruan, template, balasan AI, atau validasi judul.
- Aksesibilitas: label `aria-label`, `role`, `aria-live`, fokus terlihat, dan dukungan `prefers-reduced-motion`.
- Catatan: teks HTML/CSS/JS dihasilkan dari `index.html` lama di root; file lama itu sekarang sudah tidak ada.
- Database: Supabase hanya dipakai sebagai database. Autentikasi, login, dan fungsi keamanan dibuat sendiri oleh proyek. Skema ada di `backend/database/schema.sql` (belum dijalankan di Supabase). Tabel: `account`, `token`, `conversation` (dengan `project`, `chat_context`, `chat` jsonb), `ai_generated_code` (dengan `is_draft`), `ai_research_result`, `plan`, `brainstorming`, `ai_result`. Tabel `chat` dan `brainstorming_answer` tidak dipakai lagi.
- Rencana backend: dibuat dulu untuk register dan login saja. Token (tipe `jwt` atau `refresh`, disimpan sebagai hash di tabel `token`) dipakai untuk riwayat login dan pemeriksaan sesi; login nanti memakai Supabase SDK untuk Go.
- Middleware percobaan: `backend/functions/session.go` berisi `WithSession` dan `TokenFromRequest` untuk mengecek token dari header `Authorization: Bearer <token>` atau cookie `token`; bila token kadaluwarsa, middleware akan mencoba refresh pakai mock `RefreshToken`; bila tidak ada token valid dan tidak bisa di-refresh, API mengembalikan 401. Prototipe ini menggunakan mock di `backend/functions/token.go` dan belum terhubung ke database atau sistem session sungguhan.
- Folder `skills/` berisi panduan pengembangan proyek (16 file `.md`). AI hanya dipakai sebagai alat bantu pengembangan, bukan fitur aplikasi; skill tentang fitur AI, pemasaran, keuangan, game, GIS, dan lainnya sudah dihapus:
    - `skills/design/` (3 file) — UI, UX, review tampilan akhir.
    - `skills/engineering/` (9 file) — frontend, backend, arsitektur, minimal change, review kode, prototipe cepat, onboarding kode, alur git, penulisan teknis.
    - `skills/testing/` (3 file) — audit aksesibilitas, pemeriksa realitas, otomasi tes.
    - `skills/security/` (1 file) — audit kode buatan AI.
- Skill yang sudah dibaca: `engineering-frontend-developer.md`, `engineering-minimal-change-engineer.md`, `engineering-code-reviewer.md`, `design-ui-finish-gate-reviewer.md`, `design-ux-architect.md`.
- Hasil tinjauan skills terhadap frontend (belum diubah, hanya catatan):
    - Tidak ada blocker yang ditemukan. `node --check frontend/script.js` lolos.
    - Tindak lanjut yang dicatat:
        1. Selesai (15/12/2026 - 20:18): modal sudah menahan fokus (Tab/Shift+Tab berputar di dalam modal) dan mengembalikan fokus ke tombol pembuka saat modal ditutup, termasuk saat dibuka dari menu popup.
        2. Selesai (15/12/2026 - 20:14): tombol tab Chat/Preview sudah memakai `aria-selected` dan `role="tab"`; `#tabs` memakai `role="tablist"`.
        3. Selesai (15/12/2026 - 20:13): gaya inline di HTML buatan JS sudah dipindah ke kelas CSS di `frontend/styles.css`.
    - Aturan minimal change: perubahan hanya dilakukan bila diminta, agar tidak mengubah perilaku tanpa perlu.

19/12/2026 - 23:21
Penjelasan perubahan: Menambah backend autentikasi register: endpoint `POST /api/register` dan `POST /api/register/verify`, pengecekan session sungguhan ke Supabase, middleware `WithSession` berbasis token database, pembuatan akun dan token (sesi register lalu sesi verifikasi, 10 menit), hash password sha256, penghapusan akun bila verifikasi gagal, dan loader `.env`. Ditambah tipe request/response dan helper Supabase REST (tanpa SDK). `go build ./...` dan `go vet ./...` lolos. Belum diuji dengan kredensial Supabase.

20/12/2026 - 07:14
Penjelasan perubahan: Perubahan dari pengguna: `frontend/styles.css` `.in` diberi `z-index: 999` dan `frontend/script.js` ditambah `console.log(selectElement(".in"))` di blok `load`. Sesuai permintaan, `.in` dibuat tidak terlihat (`visibility: hidden`) dan `#boot` diberi `position: relative` agar `z-index: 99999` berlaku dan elemen `.in` berada di belakang lapisan boot. `node --check frontend/script.js` lolos. Tampilan belum dibuka di browser.

20/12/2026 - 07:19
Penjelasan perubahan: Perubahan dari pengguna di `frontend/script.js` blok `load`: `next` diubah jadi `true` dan ditambah `selectElement(".in").style.visibility = "block"` di cabang `else`. Nilai `block` tidak valid untuk `visibility` dan `selectElement(".in")` bisa `null` saat belum ada elemen. Saya ganti jadi `document.querySelectorAll(".in")` dan `el.style.visibility = "visible"` agar semua elemen `.in` terlihat lagi tanpa error. `node --check frontend/script.js` lolos. Tampilan belum dibuka di browser.

20/12/2026 - 07:25
Penjelasan perubahan: Pengguna menambah parameter `is_class` pada `selectElement(object, is_class)` di `frontend/script.js`. Semua pemanggilan `selectElement` saya sesuaikan jadi 2 parameter: `false` untuk selector tunggal, dan `true` untuk `.in` yang memakai `querySelectorAll`. `node --check frontend/script.js` lolos. Perilaku belum dicek di browser.

20/12/2026 - 07:29
Penjelasan perubahan: Menambahkan deklarasi `const mob = () => window.matchMedia("(max-width: 759px)").matches` di `frontend/script.js` tepat di bawah `selectElement`, memakai breakpoint yang sama dengan CSS (`max-width: 759px`). `node --check frontend/script.js` lolos. Perilaku belum dicek di browser.

20/12/2026 - 07:48
Penjelasan perubahan: Menambah animasi masuk (fade + geser naik 10px) di `frontend/authentication/login/styles.css` dan `frontend/authentication/register/styles.css`: header (`.lh` / `.rh`) 0.3s, kartu form (`.card`) 0.4s dengan jeda 0.08s. Animasi otomatis mati saat pengguna memilih `prefers-reduced-motion: reduce`. Tampilan belum dicek di browser.

20/12/2026 - 07:52
Penjelasan perubahan: Header (`.lh` / `.rh`) dihapus dari `frontend/authentication/login/index.html` dan `frontend/authentication/register/index.html`, beserta aturan CSS-nya. `#log` dan `#reg` diubah jadi `grid-template-rows: 1fr; place-items: center;` agar formulir tetap di tengah secara vertikal dan horizontal. Tampilan belum dicek di browser.

20/12/2026 - 07:57
Penjelasan perubahan: Memperbaiki loop redirect di `frontend/authentication/login/script.js` dan `frontend/authentication/register/script.js`: baris yang mengarahkan ke halaman lain saat tidak ada sesi dihapus. Sekarang halaman hanya redirect ke `../` jika `hasSession` true; jika tidak, halaman tetap tampil. `node --check` kedua file lolos.

20/12/2026 - 08:01
Penjelasan perubahan: Redirect saat sesi ada di `frontend/authentication/login/script.js` disamakan jadi `../../` (sebelumnya `../` yang menuju folder `/authentication/`). Hasil cek browser baru (incognito) tanpa sesi: halaman login tetap di login dan halaman register tetap di register, tidak ada loop. Loop yang masih terlihat kemungkinan karena cache browser lama; perlu hard refresh (Ctrl+Shift+R).

20/12/2026 - 08:07
Penjelasan perubahan: Rute `/authentication` di `backend/cmd/main.go` diubah dari FileServer folder register jadi redirect 302 ke `/authentication/register/`. `gofmt`, `go build ./...`, `go vet ./...` lolos. Diuji di server sementara port 8090: `/authentication` mengembalikan 302 ke `/authentication/register/` dan halaman register 200. Server yang sedang jalan perlu di-restart agar rute baru aktif.

20/12/2026 - 08:09
Penjelasan perubahan: Menambah rute `/authentication/{$}` di `backend/cmd/main.go` yang redirect 302 ke `/authentication/register/`, agar `/authentication/` (dengan garis miring) juga pindah ke register dan tidak menampilkan daftar folder. `go build ./...` dan `go vet ./...` lolos. Diuji di server sementara port 8091: kedua path redirect ke register, login dan register tetap 200. Server perlu di-restart.

20/12/2026 - 08:24
Penjelasan perubahan: Register backend diubah: satu token dipakai ulang. `token` dapat kolom `purpose`; `createToken` menyimpan purpose, `updateToken` mengganti purpose dan memperpanjang `expired_at`. Register membuat token purpose `register`, lalu memperbaruinya jadi `verify` (+10 menit, cookie sama). `VerifyEmail` memakai middleware baru `WithPurpose("verify", ...)`; jika gagal (JSON salah atau penyimpanan email gagal) akun dihapus, token dinonaktifkan, cookie dihapus. Semua token tetap `jwt`. `accountId` dihapus dari respons register dan tidak dikirim ke frontend; backend tetap memakai `account_id` dari sesi. `schema.sql` dan `migrate.sql` ditambah kolom `purpose` dan `email`. `go build ./...` dan `go vet ./...` lolos. Belum diuji ke Supabase sungguhan.

20/12/2026 - 08:26
Penjelasan perubahan: Purpose dipindah ke dalam JWT. Ditambah `backend/functions/jwt.go` (JWT HS256 buatan sendiri dengan klaim `sub` = account_id, `purpose`, `iat`, `exp`; rahasia dari env `JWT_SECRET`). Kolom `purpose` di tabel token dihapus dari `schema.sql` dan `migrate.sql`. Register: token JWT purpose `register` disimpan hash-nya di Supabase dan cookie, lalu diganti JWT baru purpose `verify` (+10 menit) dengan baris token yang sama (`updateToken` mengganti `token_hash` dan `expired_at`), cookie diperbarui. `findToken` sekarang memeriksa tanda tangan & exp JWT, mencocokkan `sub` dengan `account_id`, dan mengambil purpose dari klaim. `go build ./...` dan `go vet ./...` lolos. Butuh `JWT_SECRET` di `backend/.env`. Belum diuji ke Supabase.

20/12/2026 - 08:34
Penjelasan perubahan: Menambah klaim `username` di JWT (`backend/functions/jwt.go`). Register menyimpan username ke token `register` lalu token `verify` tanpa mengambil ulang uuid lewat username. Setelah verifikasi berhasil, `VerifyEmail` mematikan token sebelumnya lalu membuat sesi login (purpose `session`, cookie `token`, 7 hari) dan refresh token (purpose `refresh`, tipe `refresh`, cookie `refresh_token`, 30 hari), keduanya berisi username. `findToken` mengembalikan username dari klaim JWT, middleware mengisi header `X-Username` untuk handler. `go build ./...` dan `go vet ./...` lolos. Belum diuji ke Supabase sungguhan.

20/12/2026 - 08:41
Penjelasan perubahan: Menambah endpoint `POST /api/refresh` (middleware `WithPurpose("session")`) dan handler `RefreshSession` di `backend/functions/auth.go`. Pembuatan sesi login dan refresh token dipindah ke helper `issueSession` yang dipakai verifikasi dan refresh: token lama dimatikan, lalu dibuat token sesi 7 hari dan refresh token 30 hari baru beserta cookienya. Frontend memanggil `/api/refresh` saat halaman dibuka: di `frontend/script.js` blok `load`, serta di `frontend/authentication/login/script.js` dan `frontend/authentication/register/script.js` setelah `hasSession` true sebelum redirect. `go build ./...`, `go vet ./...`, dan `node --check` ketiga file JS lolos. Belum diuji di browser dan ke Supabase sungguhan.

20/12/2026 - 08:46
Penjelasan perubahan: Menambah `fmt.Println("err: ", err)` di semua penanganan error pada alur autentikasi: `backend/functions/jwt.go`, `backend/functions/auth.go`, `backend/functions/supabase.go`, `backend/functions/session.go`, dan `CheckSession` di `backend/functions/handlers.go`. Error yang sebelumnya diabaikan (`_ = ...`) kini dicek dan dicetak juga. `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 08:47
Penjelasan perubahan: Form register di `frontend/authentication/register/script.js` dihubungkan ke backend. Saat submit, JS mengirim `POST /api/register` berisi `username` (dari kolom email) dan `password`, lalu `POST /api/register/verify` dengan `email` = username. Jika berhasil, halaman pindah ke `../../`; jika gagal, pesan error dari backend tampil di `#re` dan tombol aktif kembali. `node --check` lolos. Belum diuji di browser.

20/12/2026 - 08:51
Penjelasan perubahan: `backend/functions/env.go` ditulis ulang tanpa `bufio`. `LoadEnv` kini membaca `.env` dengan `os.ReadFile`, lalu mengisi env memakai `os.Setenv`. Ditambah fungsi `GetEnv(key)` untuk mengambil env tertentu. `jwt.go` dan `supabase.go` memakai `GetEnv` alih-alih `os.Getenv` langsung. `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 08:54
Penjelasan perubahan: `backend/functions/env.go` kini memakai `github.com/joho/godotenv`. `LoadEnv` membaca `.env` dengan `godotenv.Read` dan menyimpannya di variabel `envValues`. `GetEnv(key)` mengambil nilai dari `envValues`, tanpa `os`. Modul `github.com/joho/godotenv` ditambahkan ke `go.mod` (permintaan pengguna). `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 08:59
Penjelasan perubahan: `backend/functions/env.go` versi pengguna dibaca: `GetEnv` memanggil `godotenv.Load("../.env")` lalu `os.Getenv(key)`, dan `LoadEnv` sudah tidak ada. Karena itu panggilan `functions.LoadEnv()` di `backend/cmd/main.go` dihapus agar bisa dibangun. `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 09:03
Penjelasan perubahan: Pengguna memindahkan `godotenv.Load("../.env")` ke `backend/cmd/main.go` (dimuat sekali saat server mulai) dan menghapus `backend/functions/env.go`. Saya membuat lagi `backend/functions/env.go` berisi `GetEnv(key)` yang memanggil `os.Getenv(key)`, agar pemanggil `GetEnv` di `jwt.go` dan `supabase.go` tetap jalan. `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 09:09
Penjelasan perubahan: Di `backend/functions/supabase.go` (`supabaseRequest`), bila balasan Supabase berstatus gagal dan berisi kode `42501`, error hanya dicetak lalu dianggap sukses (status 200) karena data sudah tersimpan. `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 09:13
Penjelasan perubahan: Di `findToken` (`backend/functions/supabase.go`), bila balasan Supabase berisi error `42501` (berupa objek, bukan array baris), data dianggap tersimpan dan token dianggap valid memakai klaim JWT (`claims.Sub`, `claims.Username`, tipe `jwt`, `claims.Purpose`, `exp`). `go build ./...` dan `go vet ./...` lolos.

20/12/2026 - 10:04
Penjelasan perubahan: Research mekanisme login ditulis di `.rsch/login.txt` (syarat keamanan minimum, UI/UX, potensi kesalahan, sumber). Bagian yang bisa diterapkan ke register sudah diterapkan: file baru `backend/functions/password.go` (PBKDF2-HMAC-SHA256 600.000 iterasi + salt acak, `checkPassword` constant-time yang masih menerima hash sha256 lama); `RegisterAccount` memakai `hashPassword`, username di-trim dan dijadikan huruf kecil, password dibatasi maksimal 128 karakter, dan pesan error ke klien dibuat umum tanpa detail database; form register mendapat `role="alert"`/`aria-live`, `autocomplete="username"`, `autocapitalize="none"`, `spellcheck="false"`, dan `maxlength="128"`. `go build ./...` dan `go vet ./...` lolos. Belum diuji di browser.

20/12/2026 - 10:09
Penjelasan perubahan: Endpoint login dibuat. `backend/functions/login.go`: `LoginAccount` membaca `{username, password}`, menormalkan username, mengecek pembatas percobaan, mengambil akun lewat `getAccountByUsername`, mencocokkan password dengan `checkPassword` (constant-time), menjalankan hashing dummy jika akun tidak ada, lalu memanggil `issueSession`. Pesan gagal selalu `Username atau password salah.` `backend/functions/ratelimit.go`: pembatas percobaan in-memory, 5 gagal per 15 menit per username+IP, balas 429 + `Retry-After`. `backend/functions/supabase.go`: helper `getAccountByUsername`. `backend/types/auth.go`: `LoginRequest`. `backend/cmd/main.go`: rute `POST /api/login`. `frontend/authentication/login/script.js` kini mengirim form ke `/api/login` lalu redirect ke `../../`; `login/index.html` mendapat `role="alert"`/`aria-live` dan `maxlength="128"`. Tidak ada pencatatan percobaan login. `go build ./...`, `go vet ./...`, dan `node --check` lolos. Belum diuji ke server/Supabase.

20/12/2026 - 16:04
Penjelasan perubahan: Memindahkan kode AI (ai.go, prompts.go) ke backend/functions/ai/ dan tipe AI ke backend/types/ai/. Membuat Coordinator: deteksi kompleksitas, penyusunan rencana JSON, validasi JSON, retry maksimal 2 kali, fallback mock. Endpoint SendChat kini menyusun rencana, endpoint approve-plan ditambahkan, Project mendapat field plan/planApproved. Frontend menampilkan tombol Setuju di kiri textarea#in saat ada rencana menunggu persetujuan dan placeholder textarea berubah. go build/vet dan node --check lolos.

20/12/2026 - 16:18
Penjelasan perubahan: Memperbaiki CoordinatorPrompt di backend/functions/ai/prompts.go agar skema JSON yang diminta model sesuai dengan parsePlan (summary, steps, complexity, reply). Sebelumnya prompt meminta skema action/research/code/ask_user yang tidak cocok, sehingga rencana dari LLM selalu gagal divalidasi. Kini prompt meminta rencana + kompleksitas (database/backend/AI di dalamnya) + balasan. go build/vet dan node --check lolos; jalur mock tetap jadi fallback bila key API kosong/contoh.

20/12/2026 - 16:30
Penjelasan perubahan: Menambahkan AI Coder: backend/functions/ai/coder.go (CodeMock + GenerateCode dengan fallback mock) dan refactor completeRaw di llm.go. ApprovePlan kini memanggil GenerateCode setelah rencana disetujui, lalu menyimpan Draft (HTML) sehingga tombol Lakukan muncul. Alur teruji: kirim pesan -> rencana dibuat; setujui -> draft kode dibuat. go build/vet dan node --check lolos.

20/12/2026 - 17:00
Penjelasan perubahan: Mulai menerapkan penyimpanan DB untuk chat dan plan: tambah tipe ConversationTurn/ConversationRecord/PlanRecord di types/database.go; tambah helper Supabase createConversation, updateConversationChat, createPlan di functions/supabase.go; tambah field ConversationID dan ConversationTurns pada Project. SendChat kini membuat conversation (jika akun valid) dan menyimpan turn (user + balasan AI, termasuk plan_id saat plan dibuat) ke tabel conversation; createPlan dipanggil saat plan dihasilkan. DB error tidak memutus alur (fallback in-memory). go build/vet dan node --check lolos; uji mock SendChat/ApprovePlan lolos.

20/12/2026 - 17:30
Penjelasan perubahan: Memperbarui .env: COORDINATOR_MODEL=gemini-4-hydrogen, CODER_MODEL=gemini-3.8-flash, RESEARCHER_MODEL=z.ai/glm-4.6v-flash; menambah COORDINATOR_API_BASE dan CODER_API_BASE ke endpoint Gemini OpenAI-compatible. Key API tetap memakai GEMINI_API_KEY/ZAI_API_KEY yang sudah ada.

20/12/2026 - 17:45
Penjelasan perubahan: Menerapkan AI memakai SDK Google Gen AI (google.golang.org/genai): tambah backend/functions/ai/genai.go (completeGenAI). Complete (coordinator) dan GenerateCode (coder) kini memakai SDK bila base URL adalah generativelanguage.googleapis.com, dengan fallback ke completeRaw (HTTP) untuk provider lain dan fallback ke mock jika gagal. Dependency ditambahkan ke go.mod/go.sum. go build/vet dan uji mock lolos.

20/12/2026 - 19:30
Penjelasan perubahan: Kunci API di backend/.env diganti dengan nilai nyata (GEMINI_API_KEY, ZAI_API_KEY). parsePlan dibuat fleksibel: menerima schema asli (summary/steps/complexity/reply) maupun schema alternatif model (project_name/description/steps objek). Kompleksitas dihitung ulang bila model tidak menyertakannya. CoordinatorPrompt diperketat: hanya field yang diminta, steps array string, tanpa kode. Diuji: Coordinate dengan LLM sungguhan berhasil (0 retry) dan menghasilkan rencana; GenerateCode memanggil LLM sungguhan (fallback ke mock bila 503). go build ./... lolos.

20/12/2026 - 20:00
Penjelasan perubahan: Kolom/field `chat` pada tabel `conversation` diganti menjadi `chat` secara konsisten: types/database.go (Chat json:"chat"), supabase.go (createConversation memakai key "chat", fungsi updateConversationChat), schema.sql dan migrate.sql (kolom chat). go build/vet lolos.

20/12/2026 - 20:30
Penjelasan perubahan: Pemuatan .env di main.go dibuat robust (coba beberapa path: ../.env, .env, backend/.env, ../../backend/.env) agar kunci API terbaca walau server dijalankan dari folder berbeda. Tambah peringatan bila .env atau GEMINI_API_KEY tidak ditemukan. Coordinate mencetak error LLM dan peringatan saat fallback ke mock. go build/vet lolos.

### 20/12/2026
---
20/12/2026 - 23:17
Penjelasan perubahan: Menghapus deteksi kompleksitas Coordinator berbasis kata kunci dan fallback rencana mock saat LLM gagal. Coordinator kini diminta menilai kebutuhan database/backend/AI dari konteks, serta memilih pendekatan `direct`, `research`, atau `brainstorming` beserta alasannya. Pilihan dicatat pada hasil plan; keputusan percakapan untuk `direct` tetap memakai nilai `plan` yang diterima skema DB. Worker research dan brainstorming belum dijalankan oleh alur aplikasi.

### 21/12/2026
---
21/12/2026 - 01:20
Penjelasan perubahan: Mengembalikan semua penamaan ke `message` (ejaan bahasa Inggris yang benar) di seluruh kode dan catatan: `errorMessage`, `messageEl`, `MessageRequest`, `loginFailedMessage`, field `Message` di `types/auth.go`, `types/request.go`, dan `llm.go`, serta kunci JSON `message` di frontend dan backend (termasuk tag JSON `messages` dan `message` untuk API chat completions). `coordinator.go` kembali memakai `json.RawMessage` bawaan. Penamaan terkait tabel `conversation` tetap `chat`. `postMessage` dan event `message` di `frontend/script.js` tidak berubah. Folder `skills/` tidak diubah. `backend/cmd.exe` adalah binary lama dan perlu di-build ulang. Build penuh belum dijalankan (dependensi Go tidak bisa diunduh di sini).


22/12/2026 - 08:46
Penjelasan perubahan: Sesi registrasi dibatasi maksimal 30 menit sejak `POST /api/register`. Token purpose `register` yang dialihkan menjadi `verify` mempertahankan `exp` dan `expired_at` absolut yang sama; transisi ini tidak memperpanjang masa berlaku. Tidak ada refresh token untuk sesi registrasi. Refresh token tetap diterbitkan hanya setelah login/verifikasi selesai sebagai mekanisme sesi login. `WithSession` kini mensyaratkan purpose `session`, dan `/api/check_session` hanya melaporkan sesi login sehingga token `verify` tidak dianggap sebagai sesi login.
