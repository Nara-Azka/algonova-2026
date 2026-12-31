# Struktur Folder Baru WijakStudio (backend)

Semua file Go di `backend/functions/` dulu satu ruangan besar. Sekarang dibagi ke **7 ruangan** menurut tugas utamanya.

## Aturan satu arah

Folder hanya boleh memanggil folder **di bawahnya**:

```
cmd/main.go          merakit semua route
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

Hasil pemeriksaan kode (import nyata):

| Folder | Mengimpor |
|---|---|
| common | tidak ada |
| database | common |
| session | common, database |
| otp | common, database, session |
| project | common, database |
| account | common, database, otp, session |
| chat | ai, common, database, project |

**Analogi:** gedung bertingkat. Lantai atas boleh turun memakai fasilitas lantai bawah. Lantai bawah tidak pernah menelepon ke atas.

## Isi tiap folder

| Folder | Tugas | File |
|---|---|---|
| `common/` | Perlengkapan umum | `env.go`, `http.go` (WriteJSON, WriteError), `timeutil.go`, `validate.go` |
| `database/` | Satu-satunya pintu ke Supabase | `client.go`, `account.go`, `token.go`, `conversation.go`, `code.go`, `research.go` |
| `session/` | Gelang masuk dan satpam | `session.go`, `jwt.go`, `cookie.go`, `issue.go`, `lookup.go`, `refresh.go`, `check.go`, `mock_token.go` |
| `otp/` | Kode OTP dan email | `otp.go`, `mail.go` |
| `project/` | Daftar karya, draft, hasil | `store.go`, `handlers.go` |
| `chat/` | Chat dan petugas AI | `chat.go` |
| `account/` | Daftar, login, logout, password, pengaturan | `auth.go`, `login.go`, `logout.go`, `password.go`, `passwordreset.go`, `ratelimit.go`, `settings.go` |

`ai/` dan `types/` tidak berubah.

## Tempat lama ke tempat baru

| File lama | Sekarang |
|---|---|
| `auth.go` | `account/auth.go` (RegisterAccount); cookie dan sesi ke `session/` |
| `handlers.go` | dipecah: proyek ke `project/`, chat ke `chat/`, CheckSession ke `session/`, pengaturan ke `account/`, writeJSON dan writeError ke `common/` |
| `supabase.go` | dipecah ke 6 file di `database/`; `findToken` ke `session/lookup.go` |
| `otp.go` | `otp/otp.go`; `selectOne` dan `writeRow` ke `database/client.go`; `issuePending` ke `session/issue.go` |
| `ratelimit.go` | batas login ke `account/`, batas OTP ke `otp/` |
| `token.go` | `session/mock_token.go` (kode percobaan, tidak dipakai) |

## Perubahan nama

Fungsi yang dipakai lintas folder diubah ke huruf besar di depan, karena Go hanya membolehkan itu. Contoh: `selectOne` menjadi `database.SelectOne`, `lockOTP` menjadi `otp.LockOTP`.

## Dua perubahan kecil selain memindah

- Pengecekan `is_verified` untuk sesi kini lewat `database.IsAccountVerified`, supaya `session` tidak perlu memanggil `otp`.
- Variabel lokal `project` di `SendChat` diganti `snapshot`, agar tidak menutupi nama folder `project`.

## Cara menjalankan

Tidak berubah: dari `backend/cmd`, jalankan `go run .`
