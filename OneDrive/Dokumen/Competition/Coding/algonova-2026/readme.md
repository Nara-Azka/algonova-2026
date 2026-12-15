# Kontrak / Aturan Kerja

Dibuat: 15/12/2026 - 19:31

## Peran
1. Buffy bertindak sebagai directory architect dan frontend developer.
2. Proyek ini punya dua folder: `frontend/` dan `backend/`.
3. Fokus kerja saat ini di `frontend/`. `backend/` dibiarkan kosong sampai ada tugas.

## Membaca proyek
4. Jangan membaca file `.md` saat memeriksa proyek. Pengecualian: `readme.md` ini boleh ditulis dan dirawat.
5. Sebelum mulai, baca isi folder proyek dan periksa apakah ada perubahan.

## Menulis kode
6. File kode (`index.html`, `styles.css`, `script.js`) memakai indentasi 4 spasi.
7. HTML, CSS, dan JavaScript dipisah ke file masing-masing.
8. Jaga reabilitas: perilaku lama dipertahankan, kode valid, dan kesalahan dicek sebelum dilaporkan selesai.
9. Jangan menghapus atau mengubah file di luar permintaan. Tanya dulu bila ragu.
10. Jika ada perubahan dari pihak lain (bukan dari Buffy), laporkan.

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

## Context

- Nama proyek (sementara): WijakStudio — prototipe UI pembuat karya digital berbasis prompt.
- Bahasa antarmuka: Indonesia. Gaya: minimalis putih dan abu-abu.
- Status: data tiruan (mock), belum ada backend. Folder `backend/` masih kosong (hanya `.gitkeep`).
- Teknologi: HTML, CSS, JavaScript murni. Tanpa framework, tanpa library, tanpa proses build.
- Struktur folder:
    - `frontend/index.html` — struktur halaman, CSS dan JS eksternal, tanpa gaya/skrip inline.
    - `frontend/styles.css` — seluruh gaya, termasuk mode responsif dan `prefers-reduced-motion`.
    - `frontend/script.js` — seluruh logika aplikasi, dimuat dengan `defer`.
    - `backend/.gitkeep` — penanda folder kosong.
- Konvensi kode: indentasi 4 spasi; HTML/CSS/JS terpisah; perilaku lama dipertahankan.
- Fitur utama di `frontend/script.js`:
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
    - Notifikasi toast, banner error inline dengan tombol Retry/Tutup, modal konfirmasi, dan status simpan otomatis (`Saved`, `Saving...`, `Failed, error: tidak ada koneksi`) dengan deteksi status offline/online.
    - Data awal tiruan: proyek "Karya baru" dan proyek "Kalkulator tagihan" (sudah punya kode, versi 1, dan log).
- Aksesibilitas: label `aria-label`, `role`, `aria-live`, fokus terlihat, dan dukungan `prefers-reduced-motion`.
- Catatan: teks HTML/CSS/JS dihasilkan dari `index.html` lama di root; file lama itu sekarang sudah tidak ada.
