package account

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/otp"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
)

const loginFailedMessage = "Username/email atau password salah."

var (
	dummyHashOnce sync.Once
	dummyHash     string
)

// loginDummyHash memberi pekerjaan hashing saat akun tidak ditemukan,
// supaya waktu respons tidak membocorkan apakah akun ada.
func loginDummyHash() string {
	dummyHashOnce.Do(func() {
		h, err := hashPassword("dummy-password-untuk-timing")
		if err != nil {
			fmt.Println("err: ", err)
			return
		}
		dummyHash = h
	})
	return dummyHash
}

// LoginAccount memeriksa username dan password, lalu membuat sesi login.
func LoginAccount(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req types.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	password := req.Password
	if username == "" || password == "" {
		common.WriteError(w, http.StatusBadRequest, "Username/email dan password wajib diisi.")
		return
	}
	if len(password) > 128 {
		common.WriteError(w, http.StatusUnauthorized, loginFailedMessage)
		return
	}

	// Isian boleh username atau email.
	if strings.Contains(username, "@") {
		var rows []struct {
			Username string `json:"username"`
		}
		if err := database.SelectOne("account", "email", username, "username", &rows); err != nil {
			fmt.Println("err: ", err)
		} else if len(rows) == 1 {
			username = rows[0].Username
		}
	}

	account, err := database.GetAccountByUsername(username)
	if err != nil {
		fmt.Println("err: ", err)
		_ = checkPassword(loginDummyHash(), password)
		common.WriteError(w, http.StatusUnauthorized, loginFailedMessage)
		return
	}

	// Percobaan dihitung dulu, baru password diperiksa. Kalau urutannya dibalik,
	// tebakan yang datang bersamaan bisa melewati batas.
	allowed, err := database.TakeLoginAttempt(account.AccountID, loginMaxAttempts)
	if err != nil {
		fmt.Println("err (from SUPABASE login attempt): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal memeriksa akun. Coba lagi.")
		return
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(loginWait(account).Seconds())+1))
		common.WriteError(w, http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi nanti.")
		return
	}

	if !checkPassword(account.HashedPassword, password) {
		common.WriteError(w, http.StatusUnauthorized, loginFailedMessage)
		return
	}

	loginSucceeded(account)
	unlock := otp.LockOTP(account.AccountID)
	defer unlock()
	state, err := otp.GetOTPAccount(account.AccountID)
	if err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal memeriksa akun. Coba lagi.")
		return
	}
	if !state.IsVerified {
		if err := session.IssuePending(w, account.AccountID, account.Username); err != nil {
			fmt.Println("err: ", err)
			common.WriteError(w, http.StatusInternalServerError, "Gagal membuat sesi verifikasi.")
			return
		}
		if common.SecondsUntil(state.OtpExpiresAt) == 0 {
			otp.SendOTP(state) // dibatasi 3 kali per jam
		}
		common.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "needsVerification": true})
		return
	}
	if err := session.IssueSession(w, account.AccountID, account.Username, account.Email); err != nil {
		fmt.Println("err: ", err)
		session.ClearTokenCookie(w)
		common.WriteError(w, http.StatusInternalServerError, "Gagal membuat sesi login.")
		return
	}
	common.WriteJSON(w, http.StatusOK, types.VerifyResponse{
		OK:      true,
		Message: "Berhasil masuk.",
	})
}
