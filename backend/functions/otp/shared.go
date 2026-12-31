package otp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"

	"ai-tool-builder/functions/common"
)

// Aturan kode yang dipakai bersama oleh verifikasi email dan reset password.
const (
	TTL         = otpTTL
	Cooldown    = otpCooldown
	Window      = otpWindow
	MaxAttempts = otpMaxAttempts
	MaxSends    = otpMaxSends
)

// NewCode membuat 6 angka acak.
func NewCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// MAC membuat cap segel dari teks memakai OTP_HMAC_SECRET.
func MAC(text string) (string, error) {
	secret := common.GetEnv("OTP_HMAC_SECRET")
	if len(secret) < 32 {
		return "", errors.New("OTP_HMAC_SECRET wajib diisi, minimal 32 karakter")
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(text))
	return hex.EncodeToString(m.Sum(nil)), nil
}

// MaskEmail menyamarkan email untuk ditampilkan.
func MaskEmail(email string) string { return maskEmail(email) }

// SendMail mengirim kode lewat email untuk keperluan tertentu.
func SendMail(to, username, purpose, code string) error {
	return sendOTPMail(to, username, purpose, code)
}
