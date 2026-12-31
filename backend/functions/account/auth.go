package account

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"strings"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/otp"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
)

// RegisterAccount membuat akun baru, lalu menyiapkan satu sesi untuk langkah verifikasi.
func RegisterAccount(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req types.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	password := req.Password
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		common.WriteError(w, http.StatusBadRequest, "Email tidak valid.")
		return
	}

	if username == "" {
		common.WriteError(w, http.StatusBadRequest, "Username wajib diisi.")
		return
	}
	if len(username) > 25 {
		common.WriteError(w, http.StatusBadRequest, "Username maksimal 25 karakter.")
		return
	}
	if len(password) < 8 {
		common.WriteError(w, http.StatusBadRequest, "Password minimal 8 karakter.")
		return
	}
	if len(password) > 128 {
		common.WriteError(w, http.StatusBadRequest, "Password maksimal 128 karakter.")
		return
	}

	hashed, err := hashPassword(password)
	if err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusInternalServerError, "Gagal membuat akun. Coba lagi.")
		return
	}

	// Satu email satu akun. Email sudah tersimpan dalam huruf kecil.
	var existing []struct {
		IsVerified bool `json:"is_verified"`
	}
	if err := database.SelectOne("account", "email", email, "is_verified", &existing); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal membuat akun. Coba lagi.")
		return
	}
	if len(existing) > 0 {
		code := "email_belum_verif"
		if existing[0].IsVerified {
			code = "email_terdaftar"
		}
		common.WriteJSON(w, http.StatusConflict, map[string]string{"code": code, "error": "Email sudah terdaftar. Silakan masuk."})
		return
	}

	accountID, err := database.CreateAccount(username, email, hashed)
	if err != nil {
		// Pesan ke klien dibuat umum agar tidak membocorkan apakah username sudah ada.
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusBadRequest, "Tidak bisa membuat akun. Coba lagi atau masuk.")
		return
	}

	// Akun tetap tersimpan (is_verified = false) walau langkah berikutnya gagal.
	if err := session.IssuePending(w, accountID, username); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusInternalServerError, "Akun dibuat. Silakan masuk untuk verifikasi.")
		return
	}
	unlock := otp.LockOTP(accountID)
	defer unlock()
	if account, err := otp.GetOTPAccount(accountID); err != nil {
		fmt.Println("err: ", err)
	} else {
		otp.SendOTP(account) // jika gagal, pengguna bisa kirim ulang di halaman OTP
	}

	common.WriteJSON(w, http.StatusCreated, types.RegisterResponse{
		OK:      true,
		Message: "Akun dibuat. Lanjutkan verifikasi.",
	})
}
