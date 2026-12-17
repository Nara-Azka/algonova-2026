# Kontrak / Aturan Kerja

Dibuat: 15/12/2026 - 19:31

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
23. Data runtime disimpan di `backend/data/store.json` dan bukan bagian kode.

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

16/12/2026 - 20:21
Penjelasan perubahan: Memecah `backend/types/types.go` menjadi `backend/types/project.go` (Message, Draft, Version, Project, Store, DiskStore), `backend/types/request.go` (MessageRequest, TitleRequest, PreviewErrorRequest), dan `backend/types/response.go` (ProjectResponse, ProjectsResponse, ApplyResponse, SaveResponse, ErrorResponse), lalu menghapus `types.go`. Isi tipe tidak diubah. `go build ./...` dan `go vet ./...` lolos.

16/12/2026 - 20:38
Penjelasan perubahan: Menghapus skill yang tidak relevan di `skills/` dan menyisakan 16 file: 9 di `engineering/`, 3 di `design/`, 3 di `testing/`, 1 di `security/`. Skill tentang fitur AI, pemasaran, keuangan, game, GIS, kesehatan, penjualan, dan file pendukung repo sumber ikut dihapus karena AI hanya dipakai sebagai alat bantu pengembangan proyek. Kode proyek tidak diubah.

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
    - `backend/data/store.json` — data runtime yang dibuat otomatis; bukan kode.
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
    - `POST /api/projects/{id}/messages` — simpan pesan pengguna, tunggu 1,4 detik, lalu balasan AI tiruan; tidak membalas jika permintaan dibatalkan (Stop).
    - `POST /api/projects/{id}/stop` — catat pesan dan log penghentian.
    - `POST /api/projects/{id}/apply` — validasi kode, tunggu 1 detik, naikkan versi dan log; draft dengan kata "error" gagal sekali lalu boleh di-Retry.
    - `POST /api/projects/{id}/discard-draft`, `/layout`, `/preview-error`, `/save` — buang draft, catat simpan tata letak, catat error Preview dari `GUARD`, dan simpan data.
- Cara menjalankan: dari folder `backend/`, jalankan `go run ./cmd`. Bawaan: alamat `:8080`, frontend `../frontend`, data `data/store.json`. Buka `http://localhost:8080`.
- Frontend mengambil data dari API di origin yang sama. `frontend/script.js` tidak lagi memuat data awal tiruan, template, balasan AI, atau validasi judul.
- Aksesibilitas: label `aria-label`, `role`, `aria-live`, fokus terlihat, dan dukungan `prefers-reduced-motion`.
- Catatan: teks HTML/CSS/JS dihasilkan dari `index.html` lama di root; file lama itu sekarang sudah tidak ada.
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
