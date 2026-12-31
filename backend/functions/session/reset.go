package session

import (
	"net/http"
	"time"

	"ai-tool-builder/functions/database"
)

const (
	resetOTPCookie      = "reset_otp"
	resetPasswordCookie = "reset_password"
	resetOTPExpiry      = 15 * time.Minute // waktu untuk memasukkan kode OTP
	ResetPasswordExpiry = 3 * time.Minute  // waktu untuk mengisi password baru
)

func setResetCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// ClearResetCookies menghapus kedua cookie reset password.
func ClearResetCookies(w http.ResponseWriter) {
	setResetCookie(w, resetOTPCookie, "", -1)
	setResetCookie(w, resetPasswordCookie, "", -1)
}

// IssueResetOTP menandai browser ini sedang memasukkan OTP reset untuk sebuah email.
// Isinya sama untuk email terdaftar maupun tidak, dan tidak memberi akses apa pun.
func IssueResetOTP(w http.ResponseWriter, email string) error {
	raw, err := makeJWT(email, "", "reset_otp", resetOTPExpiry)
	if err != nil {
		return err
	}
	setResetCookie(w, resetPasswordCookie, "", -1)
	setResetCookie(w, resetOTPCookie, raw, int(resetOTPExpiry.Seconds()))
	return nil
}

// ReadResetOTP mengembalikan email dari cookie reset OTP yang masih berlaku.
func ReadResetOTP(r *http.Request) (email string, ok bool) {
	c, err := r.Cookie(resetOTPCookie)
	if err != nil {
		return "", false
	}
	claims, _, valid, err := parseJWT(c.Value)
	if err != nil || !valid || claims.Purpose != "reset_otp" {
		return "", false
	}
	return claims.Sub, true
}

// IssueResetPassword membuat sesi 3 menit untuk mengisi password baru setelah OTP benar.
func IssueResetPassword(w http.ResponseWriter, accountID, username string) error {
	raw, err := makeJWT(accountID, username, database.PurposeReset, ResetPasswordExpiry)
	if err != nil {
		return err
	}
	if err := database.CreateToken(accountID, "jwt", database.PurposeReset, raw, ResetPasswordExpiry); err != nil {
		return err
	}
	setResetCookie(w, resetOTPCookie, "", -1)
	setResetCookie(w, resetPasswordCookie, raw, int(ResetPasswordExpiry.Seconds()))
	return nil
}

// ReadResetPassword memeriksa sesi 3 menit itu, termasuk apakah sudah pernah dipakai.
func ReadResetPassword(r *http.Request) (accountID, raw string, expires time.Time, ok bool, err error) {
	c, cookieErr := r.Cookie(resetPasswordCookie)
	if cookieErr != nil || c.Value == "" {
		return "", "", time.Time{}, false, nil
	}
	id, _, _, purpose, exp, valid, err := findToken(c.Value)
	if err != nil || !valid || purpose != database.PurposeReset {
		return "", "", time.Time{}, false, err
	}
	return id, c.Value, exp, true, nil
}
