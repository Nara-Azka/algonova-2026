package account

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/otp"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
)

// Reset password: email -> OTP di auth/otp -> password baru.
//
// Email yang tidak terdaftar, atau yang jatah hariannya habis, mendapat halaman OTP pajangan:
// tidak ada baris di database, tidak ada email, dan kodenya tidak pernah bisa benar.
// Hitung mundur pajangan hanya dicatat di memori supaya tampilannya sama dengan yang asli.

// resetMinTime menyamakan lama balasan, supaya jalur pajangan yang lebih singkat tidak ketahuan.
const resetMinTime = 700 * time.Millisecond

// resetRow adalah satu baris email_otp dengan purpose "reset", atau pajangannya di memori.
type resetRow struct {
	CodeHMAC      string `json:"code_hmac"`
	ExpiresAt     string `json:"expires_at"`
	Attempts      int    `json:"attempts"`
	AttemptsSince string `json:"attempts_since"`
	SendCount     int    `json:"resend_otp_count"`
	SendSince     string `json:"resend_otp_since"`
	ConsumedAt    string `json:"consumed_at"`
	AccountID     string `json:"account"`
	exists        bool   // sudah ada di email_otp
	dummy         bool   // pajangan, tidak ada di database
}

type resetReply struct {
	OK          bool   `json:"ok"`
	Purpose     string `json:"purpose"`
	Message     string `json:"message,omitempty"`
	MaskedEmail string `json:"maskedEmail,omitempty"`
	ExpiresIn   int    `json:"expiresIn"`
	ResendIn    int    `json:"resendIn"`
}

// Kunci per email supaya permintaan serentak tidak melewati batas. Jumlahnya tetap
// agar email acak tidak menghabiskan memori. Hanya berlaku untuk satu server.
var resetLocks [256]sync.Mutex

func lockReset(email string) func() {
	n := sha256.Sum256([]byte(email))[0]
	resetLocks[n].Lock()
	return resetLocks[n].Unlock
}

// dummyResets menyimpan hitungan pajangan. Jumlahnya dibatasi agar tidak menghabiskan memori.
var (
	dummyMu     sync.Mutex
	dummyResets = map[string]resetRow{}
)

const maxDummyResets = 10000

func saveDummy(email string, row resetRow) {
	dummyMu.Lock()
	defer dummyMu.Unlock()
	if len(dummyResets) >= maxDummyResets {
		for key, old := range dummyResets {
			if n, _ := common.WindowOf(1, old.SendSince, otp.Window); n == 0 {
				delete(dummyResets, key)
			}
		}
		if len(dummyResets) >= maxDummyResets {
			clear(dummyResets)
		}
	}
	dummyResets[email] = row
}

// loadReset membaca pajangan bila ada, selain itu baris di database.
func loadReset(email string) (resetRow, error) {
	dummyMu.Lock()
	row, ok := dummyResets[email]
	dummyMu.Unlock()
	if ok {
		return row, nil
	}
	return loadRealReset(email)
}

func loadRealReset(email string) (resetRow, error) {
	var rows []resetRow
	if err := database.SelectOTP(database.PurposeReset, "email", email, "code_hmac,expires_at,attempts,attempts_since,resend_otp_count,resend_otp_since,consumed_at,account", &rows); err != nil {
		return resetRow{}, err
	}
	if len(rows) == 0 {
		return resetRow{}, nil
	}
	rows[0].exists = true
	if rows[0].ConsumedAt != "" {
		rows[0].ExpiresAt = "" // kode sudah dipakai
	}
	return rows[0], nil
}

func resetState(row resetRow, email string) resetReply {
	res := resetReply{OK: true, Purpose: "reset", MaskedEmail: otp.MaskEmail(email), ExpiresIn: common.SecondsUntil(row.ExpiresAt)}
	if res.ExpiresIn > 0 {
		res.ResendIn = max(0, res.ExpiresIn-int((otp.TTL-otp.Cooldown).Seconds()))
	}
	if n, wait := common.WindowOf(row.SendCount, row.SendSince, otp.Window); n >= otp.MaxSends {
		res.ResendIn = int(wait.Seconds()) + 1
	}
	return res
}

func resetCodeMAC(email, code string) (string, error) {
	return otp.MAC("reset:" + email + ":" + code)
}

// newResetCode membuat dan menyimpan kode baru. Panggil sambil memegang lockReset.
func newResetCode(email string, row resetRow) (resetRow, string, error) {
	code, err := otp.NewCode()
	if err != nil {
		return row, "", err
	}
	if row.CodeHMAC, err = resetCodeMAC(email, code); err != nil {
		return row, "", err
	}
	now := time.Now().UTC()
	count, _ := common.WindowOf(row.SendCount, row.SendSince, otp.Window)
	if count == 0 {
		row.SendSince = now.Format(time.RFC3339Nano)
	}
	row.SendCount = count + 1
	row.ExpiresAt = now.Add(otp.TTL).Format(time.RFC3339Nano)
	if row.dummy {
		saveDummy(email, row)
		return row, code, nil
	}
	err = database.SaveOTP(database.PurposeReset, "account", row.AccountID, row.exists, map[string]any{
		"email": email, "code_hmac": row.CodeHMAC, "expires_at": row.ExpiresAt,
		"resend_otp_count": row.SendCount, "resend_otp_since": row.SendSince,
		"created_at": now.Format(time.RFC3339Nano), "consumed_at": nil,
	})
	return row, code, err
}

// startReset menentukan apakah permintaan baru ini asli atau pajangan.
// Asli hanya bila email terdaftar dan jatah 3 kali per hari masih ada.
func startReset(email string, row resetRow) (resetRow, error) {
	var accounts []types.Account
	if err := database.SelectOne("account", "email", email, "account_id", &accounts); err != nil {
		return row, err
	}
	allowed := false
	if len(accounts) == 1 {
		unlock := otp.LockOTP(accounts[0].AccountID)
		ok, _, err := takePasswordReset(accounts[0].AccountID)
		unlock()
		if err != nil {
			return row, err
		}
		allowed = ok
	}
	if !allowed {
		row.dummy, row.AccountID = true, ""
		return row, nil
	}
	real, err := loadRealReset(email)
	if err != nil {
		return row, err
	}
	real.AccountID = accounts[0].AccountID
	dummyMu.Lock()
	delete(dummyResets, email)
	dummyMu.Unlock()
	return real, nil
}

// sendResetMail mengirim kode di belakang layar. Pajangan tidak dikirimi apa pun.
func sendResetMail(email, code string, row resetRow) {
	if row.dummy {
		return
	}
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				fmt.Println("err (from RESET mail panic): ", rec)
			}
		}()
		var accounts []types.Account
		if err := database.SelectOne("account", "account_id", row.AccountID, "username", &accounts); err != nil || len(accounts) != 1 {
			fmt.Println("err (from RESET account): ", err)
			return
		}
		if err := otp.SendMail(email, accounts[0].Username, "reset password", code); err != nil {
			fmt.Println("err smtp (reset): ", err)
		}
	}()
}

// evenTime menahan balasan sampai resetMinTime berlalu. Balasan kecil baru dikirim saat handler selesai.
func evenTime(start time.Time) { time.Sleep(resetMinTime - time.Since(start)) }

// ForgotPassword menerima email lalu menyiapkan langkah OTP. Balasannya selalu sama.
func ForgotPassword(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		common.WriteError(w, http.StatusBadRequest, "Masukkan alamat email yang valid, bukan username.")
		return
	}
	defer evenTime(time.Now())
	defer lockReset(email)()
	row, err := loadReset(email)
	if err == nil && resetState(row, email).ResendIn == 0 {
		if row, err = startReset(email, row); err == nil {
			var code string
			if row, code, err = newResetCode(email, row); err == nil {
				sendResetMail(email, code, row)
			}
		}
	}
	if err == nil {
		err = session.IssueResetOTP(w, email)
	}
	if err != nil {
		fmt.Println("err (from RESET forgot): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Permintaan reset gagal. Coba lagi.")
		return
	}
	common.WriteJSON(w, http.StatusOK, resetState(row, email))
}

// ForOTP memilih tujuan halaman OTP: reset bila browser punya sesi reset, selain itu verifikasi email.
func ForOTP(reset func(http.ResponseWriter, *http.Request, string), verifyEmail http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := session.ReadResetOTP(r)
		if !ok {
			verifyEmail(w, r)
			return
		}
		defer evenTime(time.Now())
		defer lockReset(email)()
		reset(w, r, email)
	}
}

func resetUnavailable(w http.ResponseWriter, err error) {
	fmt.Println("err (from RESET otp): ", err)
	common.WriteError(w, http.StatusServiceUnavailable, "Verifikasi gagal. Coba lagi.")
}

func ResetOTPStatus(w http.ResponseWriter, r *http.Request, email string) {
	row, err := loadReset(email)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	common.WriteJSON(w, http.StatusOK, resetState(row, email))
}

func ResetOTPResend(w http.ResponseWriter, r *http.Request, email string) {
	row, err := loadReset(email)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	if state := resetState(row, email); state.ResendIn > 0 {
		state.OK, state.Message = false, "Belum bisa mengirim kode. Maksimal 3 kali per jam."
		common.WriteJSON(w, http.StatusTooManyRequests, state)
		return
	}
	if !row.exists {
		row.dummy = true // tidak ada permintaan asli untuk email ini
	}
	row, code, err := newResetCode(email, row)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	sendResetMail(email, code, row)
	common.WriteJSON(w, http.StatusOK, resetState(row, email))
}

func ResetOTPVerify(w http.ResponseWriter, r *http.Request, email string) {
	var req types.VerifyRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || len(req.Code) != 6 {
		common.WriteError(w, http.StatusBadRequest, "Kode harus 6 digit.")
		return
	}
	row, err := loadReset(email)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	count, wait := common.WindowOf(row.Attempts, row.AttemptsSince, otp.Window)
	if count >= otp.MaxAttempts {
		common.WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Terlalu banyak percobaan. Coba lagi dalam %d menit.", int(wait.Minutes())+1))
		return
	}
	if common.SecondsUntil(row.ExpiresAt) == 0 {
		common.WriteError(w, http.StatusBadRequest, "Kode sudah kedaluwarsa. Kirim ulang kode.")
		return
	}
	since := row.AttemptsSince
	if count == 0 {
		since = time.Now().UTC().Format(time.RFC3339Nano)
	}
	// Percobaan dicatat dulu, baru kode diperiksa.
	if row.dummy {
		row.Attempts, row.AttemptsSince = count+1, since
		saveDummy(email, row)
	} else if err := database.SaveOTP(database.PurposeReset, "account", row.AccountID, true, map[string]any{"attempts": count + 1, "attempts_since": since}); err != nil {
		resetUnavailable(w, err)
		return
	}
	hash, err := resetCodeMAC(email, req.Code)
	if err != nil || !hmac.Equal([]byte(hash), []byte(row.CodeHMAC)) || row.dummy {
		common.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Kode salah. Sisa percobaan: %d.", otp.MaxAttempts-count-1))
		return
	}
	// Kode hanya bisa dipakai sekali.
	if err := database.SaveOTP(database.PurposeReset, "account", row.AccountID, true, map[string]any{"consumed_at": time.Now().UTC().Format(time.RFC3339Nano)}); err != nil {
		resetUnavailable(w, err)
		return
	}
	var accounts []types.Account
	if err := database.SelectOne("account", "account_id", row.AccountID, "account_id,username", &accounts); err != nil || len(accounts) != 1 {
		resetUnavailable(w, fmt.Errorf("akun reset tidak terbaca: %v", err))
		return
	}
	if err := session.IssueResetPassword(w, accounts[0].AccountID, accounts[0].Username); err != nil {
		resetUnavailable(w, err)
		return
	}
	common.WriteJSON(w, http.StatusOK, resetReply{OK: true, Purpose: "reset", Message: "Kode benar. Buat password baru."})
}

// ResetStatus memberi tahu halaman reset apakah pengguna sudah lolos OTP.
func ResetStatus(st *types.Store, w http.ResponseWriter, r *http.Request) {
	_, _, expires, ok, err := session.ReadResetPassword(r)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	left := 0
	if ok {
		left = max(0, int(time.Until(expires).Seconds()))
	}
	common.WriteJSON(w, http.StatusOK, map[string]any{"verified": left > 0, "expiresIn": left})
}

// ResetPassword mengganti password, lalu mengeluarkan akun dari semua perangkat.
func ResetPassword(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		common.WriteError(w, http.StatusBadRequest, "Password harus 8 sampai 128 karakter.")
		return
	}
	accountID, raw, _, ok, err := session.ReadResetPassword(r)
	if err != nil {
		resetUnavailable(w, err)
		return
	}
	var used bool
	var hashed string
	if ok {
		if hashed, err = hashPassword(req.Password); err == nil {
			used, err = database.ConsumeToken(raw) // sesi hanya bisa dipakai sekali
		}
		if err != nil {
			resetUnavailable(w, err)
			return
		}
	}
	if !used {
		session.ClearResetCookies(w)
		common.WriteError(w, http.StatusUnauthorized, "Waktu 3 menit sudah habis. Ulangi dari awal.")
		return
	}
	if err := database.UpdatePassword(accountID, hashed); err != nil {
		fmt.Println("err (from RESET password): ", err)
		session.ClearResetCookies(w)
		common.WriteError(w, http.StatusServiceUnavailable, "Password gagal diganti. Ulangi dari awal.")
		return
	}
	message := "Password berhasil diganti. Silakan masuk."
	if err := database.DeactivateTokens(accountID); err != nil {
		fmt.Println("err (from RESET logout): ", err)
		message = "Password berhasil diganti, tetapi perangkat lain mungkin masih masuk."
	}
	if err := database.ResetAccountLoginFailures(accountID); err != nil {
		fmt.Println("err (from RESET login count): ", err)
	}
	session.ClearResetCookies(w)
	session.ClearTokenCookie(w)
	session.ClearRefreshCookie(w)
	common.WriteJSON(w, http.StatusOK, types.VerifyResponse{OK: true, Message: message})
}
