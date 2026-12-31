package session

import (
	"fmt"
	"net/http"
	"strings"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
)

// WithSession adalah middleware yang mengecek token di database Supabase.
// Jika token valid dan belum kadaluwarsa, request diteruskan.
// Jika tidak, middleware mengembalikan 401.
func WithSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := authenticate(w, r, "")
		if !ok {
			return
		}
		next(w, r)
	}
}

// WithPurpose seperti WithSession, tetapi token harus punya purpose tertentu.
func WithPurpose(purpose string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := authenticate(w, r, purpose)
		if !ok {
			return
		}
		next(w, r)
	}
}

// authenticate memeriksa token, lalu mengisi header akun untuk handler berikutnya.
func authenticate(w http.ResponseWriter, r *http.Request, purpose string) (string, bool) {
	raw, err := TokenFromRequest(r)
	if err != nil || raw == "" {
		if err != nil {
			fmt.Println("err: ", err)
		}
		common.WriteError(w, http.StatusUnauthorized, "Token tidak ditemukan.")
		return "", false
	}

	accountID, username, _, tokenPurpose, _, ok, err := findToken(raw)
	if err != nil {
		fmt.Println("err (from SESSION token lookup): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Validasi sesi gagal. Coba lagi.")
		return "", false
	}
	if !ok {
		fmt.Println("err (from SESSION validation): token JWT, token DB, or expiry check rejected")
		common.WriteError(w, http.StatusUnauthorized, "Token tidak valid atau sudah kadaluwarsa.")
		return "", false
	}
	if purpose == "pending" {
		if tokenPurpose != "verify" && tokenPurpose != "session" {
			common.WriteError(w, http.StatusForbidden, "Token tidak berlaku untuk langkah ini.")
			return "", false
		}
	} else if purpose == "" {
		// Sesi biasa: token harus purpose session DAN akun sudah terverifikasi.
		verified, err := database.IsAccountVerified(accountID)
		if err != nil {
			fmt.Println("err: ", err)
			common.WriteError(w, http.StatusServiceUnavailable, "Validasi akun gagal. Coba lagi.")
			return "", false
		}
		if tokenPurpose != "session" || !verified {
			common.WriteError(w, http.StatusForbidden, "Email belum diverifikasi.")
			return "", false
		}
	} else if tokenPurpose != purpose {
		common.WriteError(w, http.StatusForbidden, "Token tidak berlaku untuk langkah ini.")
		return "", false
	}

	r.Header.Set("X-Account-ID", accountID)
	r.Header.Set("X-Username", username)
	// Tanda tangan sudah diperiksa findToken; di sini hanya mengambil email.
	claims, _, _, _ := parseJWT(raw)
	r.Header.Set("X-Email", claims.Email)
	r.Header.Set("X-Session-Token", raw)
	r.Header.Set("X-Token-Purpose", tokenPurpose)
	return accountID, true
}

// TokenFromRequest membaca token dari header Authorization atau cookie token.
// Header diutamakan. Jika tidak ada, baca cookie "token".
func TokenFromRequest(r *http.Request) (string, error) {
	if hdr := r.Header.Get("Authorization"); hdr != "" {
		const prefix = "Bearer "
		if strings.HasPrefix(hdr, prefix) {
			token := strings.TrimSpace(hdr[len(prefix):])
			if token != "" {
				return token, nil
			}
		}
		err := http.ErrNotSupported
		fmt.Println("err: ", err)
		return "", err
	}

	if c, err := r.Cookie("token"); err == nil && c.Value != "" {
		return c.Value, nil
	}

	err := http.ErrNotSupported
	fmt.Println("err: ", err)
	return "", err
}
