package otp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
)

const (
	otpTTL         = 5 * time.Minute
	otpCooldown    = 60 * time.Second
	otpMaxAttempts = 5 // per akun per otpWindow, lintas kode
)

type otpAccount struct {
	types.Account
	IsVerified      bool
	HasOTP          bool // sudah ada baris di email_otp
	OtpHash         string
	OtpExpiresAt    string // kosong jika tidak ada kode aktif
	OtpAttemptCount int
	OtpAttemptSince string
	OtpSendCount    int
	OtpSendSince    string
}

// Kunci per akun agar permintaan serentak tidak melewati batas.
// Hanya berlaku untuk satu instance server.
var otpLocks sync.Map

func LockOTP(id string) func() {
	m, _ := otpLocks.LoadOrStore(id, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func GetOTPAccount(id string) (otpAccount, error) {
	var a otpAccount
	var accounts []struct {
		types.Account
		IsVerified bool `json:"is_verified"`
	}
	if err := database.SelectOne("account", "account_id", id, "account_id,username,email,is_verified", &accounts); err != nil {
		return a, err
	}
	if len(accounts) == 0 {
		return a, errors.New("akun tidak ditemukan")
	}
	a.Account, a.IsVerified = accounts[0].Account, accounts[0].IsVerified
	if a.IsVerified {
		return a, nil
	}
	var rows []struct {
		CodeHMAC      string `json:"code_hmac"`
		ExpiresAt     string `json:"expires_at"`
		Attempts      int    `json:"attempts"`
		AttemptsSince string `json:"attempts_since"`
		ConsumedAt    string `json:"consumed_at"`
		InvalidatedAt string `json:"invalidated_at"`
		ResendCount   int    `json:"resend_otp_count"`
		ResendSince   string `json:"resend_otp_since"`
	}
	if err := database.SelectOTP(database.PurposeVerify, "account", id, "code_hmac,expires_at,attempts,attempts_since,consumed_at,invalidated_at,resend_otp_count,resend_otp_since", &rows); err != nil {
		return a, err
	}
	if len(rows) == 0 {
		return a, nil
	}
	r := rows[0]
	a.HasOTP = true
	a.OtpAttemptCount, a.OtpAttemptSince = r.Attempts, r.AttemptsSince
	a.OtpSendCount, a.OtpSendSince = r.ResendCount, r.ResendSince
	if r.ConsumedAt == "" && r.InvalidatedAt == "" {
		a.OtpHash, a.OtpExpiresAt = r.CodeHMAC, r.ExpiresAt
	}
	return a, nil
}

func patchOTP(id string, body map[string]any) error {
	return database.SaveOTP(database.PurposeVerify, "account", id, true, body)
}

func otpMAC(a otpAccount, code string) (string, error) {
	secret := common.GetEnv("OTP_HMAC_SECRET")
	if len(secret) < 32 {
		return "", errors.New("OTP_HMAC_SECRET wajib diisi, minimal 32 karakter")
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(a.AccountID + ":" + a.Email + ":" + code))
	return hex.EncodeToString(m.Sum(nil)), nil
}

func window(count int, since string) (int, time.Duration) {
	return common.WindowOf(count, since, otpWindow)
}

type otpReply struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message,omitempty"`
	MaskedEmail string `json:"maskedEmail,omitempty"`
	ExpiresIn   int    `json:"expiresIn"`
	ResendIn    int    `json:"resendIn"`
}

func maskEmail(email string) string {
	name, domain, ok := strings.Cut(email, "@")
	if !ok || name == "" {
		return ""
	}
	return string([]rune(name)[:1]) + "•••••@" + domain
}

func otpState(a otpAccount) otpReply {
	res := otpReply{OK: true, MaskedEmail: maskEmail(a.Email), ExpiresIn: common.SecondsUntil(a.OtpExpiresAt)}
	if res.ExpiresIn > 0 {
		res.ResendIn = max(0, res.ExpiresIn-int((otpTTL-otpCooldown).Seconds()))
	}
	if n, wait := window(a.OtpSendCount, a.OtpSendSince); n >= otpMaxSends {
		res.ResendIn = int(wait.Seconds()) + 1
	}
	return res
}

// sendOTP membuat kode baru dan mengirimnya. Panggil sambil memegang lockOTP.
func SendOTP(a otpAccount) (otpReply, int) {
	fail := func(status int, message string) (otpReply, int) {
		res := otpState(a)
		res.OK, res.Message = false, message
		return res, status
	}
	if otpState(a).ResendIn > 0 {
		return fail(http.StatusTooManyRequests, "Belum bisa mengirim kode. Maksimal 3 kali per jam.")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return fail(http.StatusInternalServerError, "Gagal membuat kode.")
	}
	code := fmt.Sprintf("%06d", n.Int64())
	hash, err := otpMAC(a, code)
	if err != nil {
		fmt.Println("err: ", err)
		return fail(http.StatusInternalServerError, "Verifikasi belum dikonfigurasi.")
	}
	count, _ := window(a.OtpSendCount, a.OtpSendSince)
	since := a.OtpSendSince
	if count == 0 {
		since = time.Now().UTC().Format(time.RFC3339Nano)
	}
	expires := time.Now().UTC().Add(otpTTL).Format(time.RFC3339Nano)
	// Dicatat sebelum dikirim: kegagalan kirim tetap dihitung.
	// attempts sengaja tidak disentuh agar kirim ulang tidak mereset batas input.
	row := map[string]any{
		"email": a.Email, "code_hmac": hash, "expires_at": expires,
		"created_at":  time.Now().UTC().Format(time.RFC3339Nano),
		"consumed_at": nil, "invalidated_at": nil,
		"resend_otp_count": count + 1, "resend_otp_since": since,
	}
	if err = database.SaveOTP(database.PurposeVerify, "account", a.AccountID, a.HasOTP, row); err != nil {
		fmt.Println("err: ", err)
		return fail(http.StatusServiceUnavailable, "Gagal menyimpan kode. Coba lagi.")
	}
	a.OtpSendCount, a.OtpSendSince, a.OtpExpiresAt = count+1, since, expires
	if err := sendOTPMail(a.Email, a.Username, "verifikasi email", code); err != nil {
		fmt.Println("err smtp: ", err)
		a.OtpExpiresAt = ""
		_ = patchOTP(a.AccountID, map[string]any{"invalidated_at": time.Now().UTC().Format(time.RFC3339Nano)})
		return fail(http.StatusBadGateway, "Email gagal dikirim. Coba kirim ulang.")
	}
	return otpState(a), http.StatusOK
}

// pendingAccount mengunci dan memuat akun yang belum terverifikasi.
func pendingAccount(w http.ResponseWriter, r *http.Request) (otpAccount, func(), bool) {
	id := r.Header.Get("X-Account-ID")
	unlock := LockOTP(id)
	a, err := GetOTPAccount(id)
	if err != nil || a.IsVerified {
		unlock()
		if err != nil {
			fmt.Println("err: ", err)
			common.WriteError(w, http.StatusServiceUnavailable, "Gagal memuat akun. Coba lagi.")
		} else {
			common.WriteError(w, http.StatusConflict, "Akun sudah terverifikasi. Silakan masuk.")
		}
		return a, nil, false
	}
	return a, unlock, true
}

func OTPStatus(st *types.Store, w http.ResponseWriter, r *http.Request) {
	a, unlock, ok := pendingAccount(w, r)
	if !ok {
		return
	}
	defer unlock()
	common.WriteJSON(w, http.StatusOK, otpState(a))
}

func OTPResend(st *types.Store, w http.ResponseWriter, r *http.Request) {
	a, unlock, ok := pendingAccount(w, r)
	if !ok {
		return
	}
	defer unlock()
	res, status := SendOTP(a)
	common.WriteJSON(w, status, res)
}

func OTPVerify(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req types.VerifyRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || len(req.Code) != 6 {
		common.WriteError(w, http.StatusBadRequest, "Kode harus 6 digit.")
		return
	}
	a, unlock, ok := pendingAccount(w, r)
	if !ok {
		return
	}
	defer unlock()

	count, wait := window(a.OtpAttemptCount, a.OtpAttemptSince)
	if count >= otpMaxAttempts {
		common.WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Terlalu banyak percobaan. Coba lagi dalam %d menit.", int(wait.Minutes())+1))
		return
	}
	if common.SecondsUntil(a.OtpExpiresAt) == 0 || a.OtpHash == "" {
		common.WriteError(w, http.StatusBadRequest, "Kode sudah kedaluwarsa. Kirim ulang kode.")
		return
	}
	since := a.OtpAttemptSince
	if count == 0 {
		since = time.Now().UTC().Format(time.RFC3339Nano)
	}
	// Percobaan dicatat dulu; kalau gagal dicatat, kode tidak diperiksa.
	update := map[string]any{"attempts": count + 1, "attempts_since": since, "verify_blocked_until": nil}
	if count+1 >= otpMaxAttempts {
		if t, err := time.Parse(time.RFC3339Nano, since); err == nil {
			update["verify_blocked_until"] = t.Add(otpWindow).Format(time.RFC3339Nano)
		}
	}
	if err := patchOTP(a.AccountID, update); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Verifikasi gagal. Coba lagi.")
		return
	}
	hash, err := otpMAC(a, req.Code)
	if err != nil || !hmac.Equal([]byte(hash), []byte(a.OtpHash)) {
		common.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Kode salah. Sisa percobaan: %d.", otpMaxAttempts-count-1))
		return
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if err := patchOTP(a.AccountID, map[string]any{"consumed_at": now}); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Verifikasi gagal. Coba lagi.")
		return
	}
	if err := database.WriteRow("PATCH", "account", "account_id", a.AccountID, map[string]any{"is_verified": true, "email_verified_at": now}); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Verifikasi gagal. Kirim ulang kode.")
		return
	}
	if err := session.IssueSession(w, a.AccountID, a.Username, a.Email); err != nil {
		fmt.Println("err: ", err)
		common.WriteError(w, http.StatusInternalServerError, "Email terverifikasi. Silakan masuk.")
		return
	}
	common.WriteJSON(w, http.StatusOK, types.VerifyResponse{OK: true, Message: "Email terverifikasi."})
}

const (
	otpMaxSends = 3
	otpWindow   = 1 * time.Hour
)
