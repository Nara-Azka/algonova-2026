package account

import (
	"errors"
	"time"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
)

const (
	resetMaxPerDay = 3
	resetWindow    = 24 * time.Hour
)

// takePasswordReset mencatat satu permintaan reset password milik accountID di tabel password.
// Mengembalikan false beserta sisa waktu tunggu bila jatah 3 kali per 24 jam sudah habis.
// Jendela 24 jam dihitung sejak permintaan pertama, bukan sejak tengah malam.
// Pemanggil harus memegang lockOTP(accountID) agar permintaan serentak tidak lolos dari batas.
// Alur lengkapnya ada di reset.go.
func takePasswordReset(accountID string) (bool, time.Duration, error) {
	var acc []struct {
		PasswordID string `json:"password_id"`
	}
	if err := database.SelectOne("account", "account_id", accountID, "password_id", &acc); err != nil {
		return false, 0, err
	}
	if len(acc) == 0 || acc[0].PasswordID == "" {
		return false, 0, errors.New("akun atau password tidak ditemukan")
	}
	id := acc[0].PasswordID

	var pw []struct {
		Count int    `json:"reset_password_count"`
		Since string `json:"reset_password_since"`
	}
	if err := database.SelectOne("password", "password_id", id, "reset_password_count,reset_password_since", &pw); err != nil {
		return false, 0, err
	}
	if len(pw) == 0 {
		return false, 0, errors.New("baris password tidak ditemukan")
	}

	count, wait := common.WindowOf(pw[0].Count, pw[0].Since, resetWindow)
	if count >= resetMaxPerDay {
		return false, wait, nil
	}
	since := pw[0].Since
	if count == 0 {
		since = time.Now().UTC().Format(time.RFC3339Nano)
	}
	err := database.WriteRow("PATCH", "password", "password_id", id, map[string]any{
		"reset_password_count": count + 1,
		"reset_password_since": since,
	})
	return err == nil, 0, err
}
