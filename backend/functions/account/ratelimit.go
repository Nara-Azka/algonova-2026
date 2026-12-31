package account

import (
	"fmt"
	"time"

	"ai-tool-builder/functions/database"
	"ai-tool-builder/types"
)

const (
	loginMaxAttempts = 5
	loginWindow      = 1 * time.Hour // sama dengan jendela waktu di take_login_attempt
)

// loginWait memperkirakan sisa waktu tunggu setelah jatah percobaan habis.
func loginWait(account types.Account) time.Duration {
	since, err := time.Parse(time.RFC3339Nano, account.LoginFailedSince)
	if err != nil || time.Since(since) >= loginWindow {
		return loginWindow
	}
	return loginWindow - time.Since(since)
}

// loginSucceeded mereset hitungan percobaan gagal di Supabase.
func loginSucceeded(account types.Account) {
	if err := database.ResetAccountLoginFailures(account.AccountID); err != nil {
		fmt.Println("err: ", err)
	}
}
