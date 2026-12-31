# Panduan WijakStudio untuk Orang Baru

Panduan ini mengikuti **perjalanan seorang pengguna**, dari studio dibuka sampai ia pulang.

*Diperbarui 25 Desember 2026, sesuai struktur folder baru dan tabel `password`.*

Setiap tahap dibagi tiga:

- **Analogi**: cerita sehari-hari, tanpa istilah teknis. Baca ini dulu.
- **Teknis**: nama file dan fungsi yang mengerjakannya, dijelaskan dengan kata biasa.
- **Cek paham**: satu pertanyaan. Jawabannya ada di paling bawah.

Kalau bagian Teknis terasa berat, baca semua Analogi dulu sampai habis, baru ulangi dari atas.

---

## Apa itu WijakStudio?

WijakStudio adalah aplikasi web untuk **membuat karya (halaman web) dengan cara mengobrol**. Pengguna mengetik keinginannya, lalu beberapa "petugas AI" mencari bahan, menyusun rencana, menulis kode, dan memeriksanya.

Anggap saja ini sebuah **studio pesanan khusus member**.

---

## Kenalan dulu dengan tokohnya

| Di cerita | Nama teknis | Artinya |
|---|---|---|
| Ruang depan yang dilihat tamu | Frontend | Tampilan di browser |
| Ruang belakang tempat petugas | Backend | Program Go di server |
| Gedung studio | Server | Komputer yang menjalankan backend |
| Loket | API | Alamat tempat browser meminta sesuatu |
| Gudang arsip | Supabase (database) | Penyimpanan permanen |
| Meja kerja | RAM | Penyimpanan sementara, kosong saat studio tutup |
| Gelang masuk | Token | Bukti bahwa kamu sudah dikenali |
| Saku baju | Cookie | Tempat browser menyimpan gelang |
| Satpam | Pemeriksa sesi | Memeriksa gelang sebelum kamu lewat |
| Surat berisi kode | OTP | Kode 6 angka lewat email |
| Kantor pos | SMTP | Layanan pengirim email |
| Tugas bernama | Fungsi | Sekumpulan langkah yang bisa dipanggil |

---

## Peta folder backend

Kode backend dulu satu ruangan besar. Sekarang dibagi ke **7 ruangan** menurut tugasnya, di `backend/functions/`.

### Analogi

Gedung bertingkat. Lantai atas boleh turun memakai fasilitas lantai bawah, tetapi lantai bawah tidak pernah menelepon ke atas.

### Teknis

```
cmd/main.go        merakit semua route
   │
account    chat
   │         │
otp      project
   │         │
session      ai
   │         │
database ────┘
   │
common   types
```

| Folder | Tugasnya |
|---|---|
| `common/` | Perlengkapan umum: baca `.env`, kirim balasan JSON, validasi isian |
| `database/` | Satu-satunya pintu ke Supabase |
| `session/` | Gelang masuk dan satpam |
| `otp/` | Kode OTP dan pengiriman email |
| `project/` | Daftar karya, draft, hasil |
| `chat/` | Chat dan petugas AI |
| `account/` | Daftar, login, logout, password, pengaturan |

Aturannya satu arah, jadi tidak ada dua folder yang saling menunggu. Fungsi yang dipakai lintas folder namanya diawali huruf besar, misalnya `database.SelectOne`.

---

## Peta perjalanan

0. Studio dibuka
1. Tamu datang
2. Mendaftar
3. Membuktikan email (OTP)
4. Masuk (login)
5. Gelang dan satpam
6. Melihat daftar karya
7. Membuat karya baru
8. Memesan lewat chat
9. Menerima atau menolak sampel
10. Merapikan karya
11. Pengaturan dan pulang

---

## Tahap 0. Studio dibuka

### Analogi

Pagi hari, penjaga membuka studio. Ia membaca **buku rahasia** (kunci gudang, akun kantor pos, dan lain-lain), menyiapkan meja kerja kosong, lalu memasang **papan petunjuk**: "mau daftar ke loket A, mau login ke loket B".

### Teknis

File: `backend/cmd/main.go`

- **Membaca `.env`**: file berisi kata sandi dan kunci. File ini tidak boleh dibagikan.
- **Membuat `st`**: tempat menampung daftar karya di meja kerja (RAM).
- **Mendaftarkan route**: daftar pasangan "alamat ke fungsi". Contoh: `POST /api/register` dijalankan oleh `RegisterAccount`.
- **`bind`**: kurir yang membawakan `st` ke fungsi yang membutuhkan.
- **Menyajikan tampilan**: isi folder `frontend` dikirim ke browser.
- **Mulai mendengarkan** di port 8080.

### Cek paham

**P0.** Kalau studio ditutup, apa yang terjadi pada barang di meja kerja?

---

## Tahap 1. Tamu datang

### Analogi

Tamu berdiri di pintu. Resepsionis bertanya, "Sudah punya gelang?"

- Ada dan masih berlaku: silakan masuk.
- Gelangnya habis tetapi punya **kupon perpanjangan**: diberi gelang baru.
- Sudah daftar tetapi belum membuktikan email: ke ruang verifikasi.
- Tidak punya apa-apa: ke meja login.

### Teknis

File: `frontend/script.js`, lalu `session/check.go` dan `session/refresh.go` di backend.

1. Browser bertanya ke `GET /api/check_session`.
2. Fungsi `CheckSession` memeriksa gelang di cookie.
3. Kalau jawabannya `needsVerification`, browser pindah ke halaman `auth/otp/`.
4. Kalau tidak ada sesi, browser mencoba `POST /api/refresh` (fungsi `RefreshSession`).
5. Kalau itu juga gagal, pengguna diarahkan ke login.

### Cek paham

**P1.** Untuk apa "kupon perpanjangan"?

---

## Tahap 2. Mendaftar

### Analogi

1. Kamu mengisi formulir: nama panggilan, email, kata sandi.
2. Resepsionis merapikan tulisanmu dan menolak isian yang asal.
3. Ia mengecek buku member: email ini sudah ada? Kalau ada, kamu disuruh masuk saja.
4. Kata sandimu **diblender jadi jus** dengan bumbu unik. Yang disimpan jusnya. Jus tidak bisa dikembalikan jadi buah.
5. Jus kata sandi disimpan di **brankas terpisah** (tabel `password`). Namamu ditulis di buku member dengan cap **BELUM TERVERIFIKASI**, beserta nomor brankasnya.
6. Kamu diberi **gelang sementara** yang hanya membuka ruang verifikasi.
7. Surat berisi kode dikirim ke emailmu.

### Teknis

File: `frontend/authentication/register/script.js` dan `backend/functions/account/auth.go`

Browser mengirim ke `POST /api/register`. Fungsi `RegisterAccount` menjalankan urutan ini:

| Urutan | Fungsi | Tugasnya |
|---|---|---|
| 1 | (di dalam `RegisterAccount`) | Huruf dikecilkan, spasi ujung dibuang. Username maksimal 25, password 8 sampai 128 |
| 2 | `hashPassword` (`account/password.go`) | Mengacak password (600.000 putaran, sengaja lambat) |
| 3 | `database.SelectOne` | Mengecek email sudah dipakai atau belum |
| 4 | `database.CreateAccount` | Dua langkah: simpan hasil acak password di tabel `password`, lalu simpan akun (`is_verified = false`) yang menunjuk ke sana lewat `password_id`. Kalau langkah kedua gagal, baris password dihapus lagi |
| 5 | `session.IssuePending` | Membuat gelang sementara, berlaku 1 jam |
| 6 | `otp.LockOTP` | Mengunci akun ini supaya tidak diproses dobel |
| 7 | `otp.SendOTP` | Membuat dan mengirim kode |

### Cek paham

**P2.** Kalau gudang arsip dicuri, mengapa pencuri tidak langsung tahu password?

---

## Tahap 3. Membuktikan email (OTP)

### Analogi

Studio ingin memastikan alamatmu asli, jadi dikirim surat berisi 6 angka.

- Studio **tidak menyimpan angkanya**, hanya **cap segel** dari angka itu.
- Saat kamu menyebut angka, studio membuat cap segel dari jawabanmu. Kalau capnya sama, kamu benar.
- Kode berlaku **5 menit**.
- Surat paling banyak **3 kali** dalam 1 jam. Jumlahnya dicatat di buku arsip, jadi tidak terhapus walau studio tutup.
- Kamu boleh menebak paling banyak **5 kali** dalam 1 jam.
- Setelah benar, cap berganti **TERVERIFIKASI** dan gelang sementara ditukar gelang penuh.

### Teknis

File: `frontend/auth/otp/`, `backend/functions/otp/otp.go`, `backend/functions/otp/mail.go`

Tiga loket:

- `GET /api/otp/status` (`OTPStatus`): menampilkan email yang disamarkan dan sisa waktu.
- `POST /api/otp/resend` (`OTPResend`): mengirim kode baru.
- `POST /api/otp/verify` (`OTPVerify`): memeriksa kode.

Saat mengirim (`sendOTP`):

1. Cek jatah dan jeda 60 detik.
2. Buat 6 angka acak.
3. `otpMAC` membuat cap segel (disebut HMAC) memakai kunci rahasia.
4. Simpan cap segel ke tabel `email_otp`, bersama hitungan kirim (`resend_otp_count` dan `resend_otp_since`).
5. `sendOTPMail` mengirim angka aslinya lewat email.

Saat memeriksa (`OTPVerify`):

1. Cek jatah percobaan dan masa berlaku.
2. **Catat percobaan dulu**, baru periksa.
3. Bandingkan cap segel.
4. Kalau cocok: kode ditandai sudah dipakai, `is_verified` jadi `true`, lalu `issueSession`.

**Lupa password** memakai halaman OTP yang sama (`account/reset.go`): isi email di `authentication/reset-password/`, masukkan kode di `auth/otp/`, lalu kembali untuk membuat password baru dalam 3 menit. Maksimal 3 permintaan per akun per 24 jam. Email yang tidak terdaftar tetap diarahkan ke halaman OTP, tetapi halaman itu hanya pajangan: tidak ada baris di database, tidak ada email, dan kodenya tidak pernah benar. Setelah password diganti, semua perangkat keluar.

Hitung mundur di layar hanya hiasan. Yang menentukan tetap server.

### Cek paham

**P3.** Mengapa percobaan dicatat sebelum kodenya diperiksa?

---

## Tahap 4. Masuk (login)

### Analogi

1. Kamu menyebut nama panggilan **atau** email, lalu kata sandi.
2. Salah 5 kali dalam 1 jam, kamu disuruh menunggu.
3. Kata sandi yang kamu sebut diblender dengan bumbu yang sama, lalu jusnya dibandingkan.
4. Kalau cocok tetapi belum terverifikasi: ke ruang verifikasi.
5. Kalau cocok dan sudah terverifikasi: diberi gelang penuh.

Jika salah, petugas hanya berkata "nama atau kata sandi salah", tanpa memberi tahu yang mana.

### Teknis

File: `backend/functions/account/` (`login.go`, `ratelimit.go`, `password.go`)

Loket: `POST /api/login`, fungsi `LoginAccount`.

| Fungsi | Tugasnya |
|---|---|
| `database.SelectOne` | Kalau yang diisi email, carikan username-nya |
| `database.GetAccountByUsername` | Mengambil data akun, termasuk hasil acak password dari tabel `password` |
| `database.TakeLoginAttempt` | Menghitung percobaan dulu; kalau jatah habis, password tidak diperiksa |
| `checkPassword` | Mencocokkan password |
| `loginSucceeded` | Mengembalikan hitungan ke 0 setelah berhasil |
| `session.IssuePending` | Untuk yang belum terverifikasi |
| `session.IssueSession` | Untuk yang sudah terverifikasi |

### Cek paham

**P4.** Mengapa pesan salahnya tidak menyebut "email tidak ada"?

---

## Tahap 5. Gelang dan satpam

### Analogi

Petugas studio **pelupa**: setiap kamu datang ke loket, ia tidak ingat wajahmu. Karena itu kamu memakai gelang.

Ada tiga gelang:

| Gelang | Berlaku | Bisa apa |
|---|---|---|
| Sementara | 1 jam | Hanya ruang verifikasi |
| Penuh | 7 hari | Semua ruang studio |
| Kupon perpanjangan | 30 hari | Menukar gelang penuh baru |

Di setiap pintu, satpam mengecek: gelangnya asli? masih berlaku? sudah dibatalkan? emailmu terverifikasi?

Kalau kamu masuk dari perangkat baru, gelang lama **dibatalkan**.

### Teknis

File: `backend/functions/session/` (`session.go`, `jwt.go`, `issue.go`, `cookie.go`, `lookup.go`) dan `database/token.go`

- `makeJWT`: membuat gelang yang ditandatangani, sehingga tidak bisa dipalsukan.
- `database.CreateToken`: mencatat sidik jari gelang di tabel `token`, bukan gelang aslinya.
- `setTokenCookie`: memasukkan gelang ke cookie yang tidak bisa dibaca JavaScript.
- `WithSession`: satpam di depan loket dashboard.
- `WithPurpose`: satpam khusus loket OTP.
- `authenticate`: langkah pemeriksaan yang dipakai satpam.
- `findToken` (`session/lookup.go`): mengecek tanda tangan, catatan database, dan masa berlaku.
- `database.DeactivateTokens`: membatalkan semua gelang lama.

### Cek paham

**P5.** Apa yang terjadi di laptop kalau kamu lalu login di HP?

---

## Tahap 6. Melihat daftar karya

### Analogi

Di dalam studio ada deretan **loker**. Tiap loker berisi satu karya, punya nomor seri panjang yang acak, dan bertuliskan nama pemiliknya. Kamu hanya boleh membuka **lokermu sendiri**.

Petugas mengambil daftar pesananmu dari gudang arsip, lalu menyiapkan lokernya di meja kerja.

### Teknis

File: `backend/functions/project/handlers.go`, `project/store.go`

- `ListProjects`: mengambil percakapan milikmu dari database, lalu menyusunnya menjadi daftar karya. Kalau belum punya, dibuatkan "Karya baru".
- `GetProject`: membuka satu karya.
- `FindProject`: mencari loker. Syaratnya **nomor cocok dan pemiliknya cocok**.
- `ownProjects`: menyaring karya milik satu akun.

Nomor seri itu disebut **UUID**.

### Cek paham

**P6.** Orang lain tahu nomor lokermu. Bisakah ia membukanya?

---

## Tahap 7. Membuat karya baru

### Analogi

Kamu meminta loker kosong. Sebelum boleh memesan, kamu memberi **label**: judul karya dan nama proyek. Setelah dilabeli, studio membuka **buku percakapan** untuk karya itu di gudang arsip.

### Teknis

- `CreateProject`: membuat karya kosong di meja kerja. **Belum** masuk database.
- `SetupProject`: memeriksa label, lalu membuat percakapan dan baris `project` di database (`database.CreateProject`).
- `ValidateTitle`: judul maksimal 50 karakter.
- `ValidateProjectName`: nama harus diawali `project-`, maksimal 50 karakter.

### Cek paham

**P7.** Loker kosong yang belum dilabeli, apakah masih ada setelah studio tutup?

---

## Tahap 8. Memesan lewat chat

### Analogi

Kamu menulis pesanan, misalnya "buatkan halaman toko kue". Lalu tim bekerja bergiliran:

1. **Pencatat** menulis pesananmu di buku percakapan.
2. **Pustakawan** mencari bahan di internet.
3. **Manajer** membaca bahan dan menyusun rencana.
4. **Tukang** membuat karyanya.
5. **Pemeriksa mutu** mengecek. Kalau kurang, tukang mengulang, paling banyak 3 kali.
6. Hasilnya ditaruh sebagai **sampel**, belum jadi karya resmi.

Selama tim bekerja, karya itu tidak menerima pesanan lain. Kamu bisa menekan **berhenti**.

### Teknis

File: `backend/functions/chat/chat.go` dan folder `backend/functions/ai/`

Loket: `POST /api/projects/{id}/chat`, fungsi `SendChat`.

Batas per akun per hari: 50 chat, 10 pembuatan kode, dan 25 riset, dihitung ulang pukul 00.00 WIB (`database/usage.go`, tabel `ai_usage_daily`).

| Urutan | Fungsi | Peran di cerita |
|---|---|---|
| 1 | `ValidateChat` (maksimal 4.000 karakter) | Pencatat |
| 2 | `database.CreateConversation` atau `database.UpdateConversationChat` | Pencatat |
| 3 | `ResearchQuestion` dan `Research` (memakai Tavily) | Pustakawan |
| 4 | `Coordinate` | Manajer |
| 5 | `GenerateCodeSpecialist` | Tukang |
| 6 | `ValidateCode` dan `ReviewGeneratedCode` | Pemeriksa mutu |
| 7 | `database.CreateGeneratedCode` | Menyimpan sampel |

Tukang hanya dipanggil kalau rencana manajer menyatakan karyanya bisa langsung dibuat.

### Aturan tanya jawab dan persetujuan

**Analogi:** sebelum tim bekerja, manajer **wajib bertanya dulu**. Kalau jawabanmu masih samar atau kurang lengkap, manajer **bertanya lagi kepadamu**, bukan menyuruh pustakawan mencari jawabannya di internet. Pustakawan baru bekerja setelah informasinya cukup, dan hanya soal **desain dan kualitas kode**. Manajer lalu menunjukkan rencana, dan **tukang baru mulai bekerja setelah kamu bilang setuju**. Fitur yang tidak pernah kamu minta ditandai terpisah dan tidak dikerjakan kecuali kamu setujui.

**Teknis (`chat/dialog.go`, `chat/plan.go`, `ai/qna.go`, `ai/approval.go`):**

1. Pesan masuk. `readDialogState` membaca riwayat untuk tahu tahapnya.
2. **Permintaan baru:** `AskQuestions` meminta minimal 1 pertanyaan (maksimal 4). Jawaban model tanpa pertanyaan ditolak dan diulang sampai 3 kali. Tidak ada riset dan tidak ada kode. Status disimpan sebagai `qna`.
3. **Kamu menjawab:** `CheckAnswers` menilai apakah informasinya cukup. Kalau ambigu atau kurang, kamu ditanya lagi (status `qna`) **tanpa riset**. Setelah 3 putaran berturut-turut, Coordinator berhenti bertanya dan membuat asumsi yang ditulis jelas di rencana.
4. **Informasi cukup:** riset (terbatas desain, kode yang baik, dan kualitas lain), lalu `Coordinate` menyusun rencana. Fitur yang tidak pernah diminta masuk `additional_features` dan tidak masuk langkah kerja.
5. **Rencana ditampilkan:** status `plan_approval`. Rencana disimpan di tabel `plan`, dan daftar fitur tambahan ikut tersimpan di riwayat chat. **Kode belum dibuat.**
6. **Kamu menjawab rencana:** `JudgeApproval` membaca jawabanmu:
   - `approve`: hanya bila jelas setuju. Fitur tambahan yang kamu setujui masuk rencana, sisanya dibuang. Baru Code Specialist bekerja.
   - `revise`: kamu minta perubahan, rencana disusun ulang.
   - `clarify`: jawabanmu samar ("hmm", "terserah"), kamu ditanya lagi. Kalau ragu antara setuju dan samar, sistem memilih bertanya.
7. Code Specialist dan pemeriksa mutu juga diberi aturan: jangan menambah fitur di luar rencana.

Setelah draf jadi, permintaan berikutnya dianggap permintaan baru, jadi tanya jawab dimulai lagi.

### Menghemat token: riwayat ramping dan ringkasan

**Analogi:** manajer tidak membaca seluruh transkrip setiap hari. Ia membaca **catatan rapat** (ringkasan inti) ditambah percakapan terakhir. Sekretaris memperbarui catatan itu setelah tiap rapat, di belakang layar.

**Teknis (`chat/history.go`, `chat/summary.go`, `ai/summary.go`):**

1. Tiap giliran diberi cap waktu (`at`).
2. Ke model hanya dikirim: ringkasan terbaru, giliran dalam 7 hari terakhir (maksimal 6), dan pesan sekarang. ID dibuang dan balasan panjang dipotong.
3. Ringkasan tidak ikut kedaluwarsa walau giliran mentahnya sudah lewat 7 hari.
4. Setelah balasan terkirim, `summarizeAsync` membuat ringkasan baru (maksimal sekitar 250 kata) di belakang layar dan menyimpannya di giliran AI itu. Kalau gagal, hanya dicatat di terminal.
5. Kode **tidak pernah diringkas**.

Fungsi pendamping:

- `GetProjectProcess`: menjawab "tim sedang di tahap apa?".
- `StopChat`: menghentikan proses.
- `finishWithChatError`: menulis pesan gagal di chat kalau ada langkah yang macet.

### Cek paham

**P8.** Siapa yang memutuskan hasil tukang sudah cukup baik?

---

## Tahap 9. Menerima atau menolak sampel

### Analogi

Seperti memesan kue: kamu lihat sampelnya dulu.

- **Terima**: sampel jadi karya resmi dan difoto untuk **album riwayat**.
- **Tolak**: sampel dibuang, karya lama tetap aman.

### Teknis

- `ApplyDraft`: memeriksa sekali lagi, menyimpan ke database, menjadikan sampel sebagai kode resmi, dan menambah versi.
- `DiscardDraft`: menghapus sampel.
- `GetProjectResult`: mengambil kode resmi dari database.

"Sampel" di kode disebut **draft**.

**Versi kode permanen:** setiap kali sampel diterima, nomor versinya (`v1`, `v2`, ...) dicatat di tabel `ai_result` bersama `code_id`. Kodenya utuh di `ai_generated_code`. Versi tidak punya keterangan, hanya nomor dan waktu. Setelah server dimulai ulang, daftar versi dipulihkan dari tabel itu.

### Cek paham

**P9.** Kalau sampel ditolak, apakah karya lama ikut hilang?

---

## Tahap 10. Merapikan karya

### Analogi

Kamu bisa ganti label, menggeser tata letak, melaporkan kalau pajangannya rusak, atau mengosongkan loker.

Satu hal penting: ada tombol **"Simpan"** yang menjawab "sudah tersimpan", padahal petugasnya **tidak menulis apa-apa**.

### Teknis

| Fungsi | Tugasnya |
|---|---|
| `RenameTitle` | Mengganti judul atau nama proyek, database ikut diperbarui |
| `SaveLayout` | Mencatat perubahan tata letak di chat (hanya di meja kerja) |
| `ReportPreviewError` | Mencatat error pratinjau |
| `SaveProject` | Hanya mengecek karya ada, lalu menjawab `saved: true` |
| `RestoreVersion` | Memulihkan kode dari versi lama. Hasilnya dicatat sebagai **versi baru** (salinan), jadi riwayat tidak hilang. Ditolak kalau AI sedang bekerja atau ada draf |
| `DeleteProject` | Menghapus proyek beserta percakapan, kode, versi, rencana, dan risetnya |

### Cek paham

**P10.** Mengapa label "Saved" di layar belum bisa dipercaya?

---

## Tahap 11. Pengaturan dan pulang

### Analogi

Di papan info kamu bisa melihat namamu dan siapa "petugas AI" yang sedang bertugas. Saat pulang, gelangmu digunting.

### Teknis

- `GetSettings` / `UpdateSettings` / `ResetSettings` (`account/settings.go`): identitas akun, pemakaian hari ini, dan pengaturan di tabel `account_settings`.
- Pengaturan AI dititipkan ke semua panggilan AI lewat `ai.WithPreferences` (`ai/preferences.go`).
- `ChangePassword` dan `DeleteAccount`: wajib memasukkan password; percobaannya memakai batas yang sama dengan login.
- `Logout` (`account/logout.go`): membatalkan semua gelang dan menghapus cookie.

### Cek paham

**P11.** Setelah logout, apakah gelang lama masih bisa dipakai?

---

## Di mana barang disimpan?

### Analogi

**Gudang arsip** tetap aman walau studio tutup. **Meja kerja** dibersihkan setiap studio tutup.

### Teknis

| Data | Disimpan di | Setelah server dimulai ulang |
|---|---|---|
| Akun, status verifikasi | Supabase (`account`) | Aman |
| Hasil acak password, batas reset password | Supabase (`password`) | Aman |
| Gelang | Supabase (`token`) | Aman |
| Cap segel OTP, jumlah percobaan, jumlah kirim ulang | Supabase (`email_otp`) | Aman |
| Data proyek (nama, judul, percakapan, kode yang dipakai) | Supabase (`project`) | Aman |
| Percakapan | Supabase (`conversation`) | Aman |
| Kode hasil dan sampel | Supabase (`ai_generated_code`) | Aman di database |
| Rencana dan hasil riset | Supabase (`plan`, `ai_research_result`) | Aman |
| Nomor dan waktu versi kode | Supabase (`ai_result`) | Aman (hanya versi yang diterapkan setelah pembaruan ini) |
| Log dan status proses | RAM | **Hilang** |
| Sampel yang sedang tampil | RAM | **Hilang** dari layar |

Setelah studio buka lagi, daftar karya disusun ulang dari percakapan yang ada di gudang.

---

## Hal yang belum beres

Sebagai orang baru, kamu perlu tahu ini.

| Masalah dalam bahasa biasa | Di kode |
|---|---|
| Tombol simpan bilang berhasil padahal tidak menyimpan | `SaveProject` |
| Sebagian catatan hilang saat server dimulai ulang | Data di RAM |
| Pintu gudang mungkin masih terbuka untuk umum | Policy `anon_full_access`, cek apakah sudah dihapus |
| Daftar terasa lambat karena menunggu kantor pos | `sendOTPMail` |
| Saat ramai, orang bisa antre karena satu kunci dipakai bersama | `st.Mu` |
| Daftar akun tidak dibatasi, bisa dipakai membanjiri inbox orang | `RegisterAccount` |
| Batas login per akun, bukan per alamat IP | `account/ratelimit.go` |
| Kode percobaan yang tidak dipakai | `session/mock_token.go` |
| Gelang belum dikunci khusus jalur aman | Cookie belum `Secure` |
| Hanya cocok dijalankan di satu server | Kunci per akun (`LockOTP`) ada di memori |
| Ada kode percobaan yang sengaja menggagalkan sekali | `Draft.Fail` di `ApplyDraft` |

Catatan jujur: panduan ini dibuat dari **membaca kode**. Alur lengkap dengan email dan database asli belum saya jalankan sendiri.

---

## Cara menjalankan

1. Jalankan `backend/database/migrate_semua.sql` di Supabase SQL Editor (aman dijalankan ulang). Database lama yang belum punya tabel `password` perlu `migrate_password_otp.sql` lebih dulu, **sekali saja**. Jangan jalankan `migrate.sql`.
2. Siapkan file `.env` di folder `backend`: kunci Supabase, `JWT_SECRET`, `OTP_HMAC_SECRET`, data `SMTP_*`, model dan kunci AI, serta `TAVILY_API_KEY`.
3. Buka terminal di `backend/cmd`.
4. Jalankan `go run .`
5. Buka `http://localhost:8080` di browser.

---

## Jawaban cek paham

- **P0.** Hilang. Yang aman hanya yang sudah masuk gudang arsip (database).
- **P1.** Supaya tidak perlu mengetik password lagi saat gelang 7 hari habis.
- **P2.** Yang disimpan hanya "jus" password, tidak bisa dikembalikan jadi buah. Password yang gampang ditebak tetap berisiko.
- **P3.** Supaya orang tidak bisa mencoba berkali-kali gara-gara catatannya gagal ditulis atau datang bersamaan.
- **P4.** Supaya orang asing tidak bisa mengetes email siapa saja yang terdaftar lewat login. Perlu diketahui, halaman daftar masih memberi tahu kalau email sudah dipakai.
- **P5.** Laptop keluar, karena gelang lamanya dibatalkan.
- **P6.** Tidak. Server juga mencocokkan pemiliknya.
- **P7.** Tidak, karena belum ada catatannya di database.
- **P8.** Pemeriksa mutu (`ReviewGeneratedCode`).
- **P9.** Tidak. Hanya sampelnya yang dibuang.
- **P10.** Karena server menjawab berhasil tanpa menyimpan apa pun.
- **P11.** Tidak, sudah dibatalkan di database.
