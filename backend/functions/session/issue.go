package session

import (
	"fmt"
	"net/http"
	"time"

	"ai-tool-builder/functions/database"
)

// issueSession mematikan token lama lalu membuat sesi login 7 hari dan refresh token baru.
func IssueSession(w http.ResponseWriter, accountID, username, email string) error {
	if err := database.DeactivateTokens(accountID); err != nil {
		fmt.Println("err: ", err)
	}

	// Sesi login berlaku 7 hari. Username ikut di token.
	const sessionExpiry = 7 * 24 * time.Hour
	sessionToken, err := makeJWT(accountID, username, "session", sessionExpiry, email)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if err := database.CreateToken(accountID, "jwt", database.PurposeLogin, sessionToken, sessionExpiry); err != nil {
		fmt.Println("err: ", err)
		return err
	}

	// Refresh token disimpan di tabel token dengan tipe refresh.
	const refreshExpiry = 30 * 24 * time.Hour
	refreshToken, err := makeJWT(accountID, username, "refresh", refreshExpiry, email)
	if err != nil {
		fmt.Println("err: ", err)
		if e := database.DeactivateTokens(accountID); e != nil {
			fmt.Println("err: ", e)
		}
		return err
	}
	if err := database.CreateToken(accountID, "refresh", database.PurposeLogin, refreshToken, refreshExpiry); err != nil {
		fmt.Println("err: ", err)
		if e := database.DeactivateTokens(accountID); e != nil {
			fmt.Println("err: ", e)
		}
		return err
	}

	ClearResetCookies(w) // halaman OTP mengikuti tindakan terakhir
	setTokenCookie(w, sessionToken, 7*24*3600)
	setRefreshCookie(w, refreshToken, 30*24*3600)
	return nil
}

// pendingExpiry adalah umur sesi sementara yang hanya boleh dipakai untuk verifikasi.
const pendingExpiry = time.Hour

// issuePending membuat sesi terbatas yang hanya bisa dipakai untuk verifikasi.
func IssuePending(w http.ResponseWriter, accountID, username string) error {
	if err := database.DeactivateTokens(accountID); err != nil {
		fmt.Println("err: ", err)
	}
	token, err := makeJWT(accountID, username, "verify", pendingExpiry)
	if err != nil {
		return err
	}
	if err := database.CreateToken(accountID, "jwt", database.PurposeVerify, token, pendingExpiry); err != nil {
		return err
	}
	ClearRefreshCookie(w)
	ClearResetCookies(w)
	setTokenCookie(w, token, int(pendingExpiry.Seconds()))
	return nil
}
