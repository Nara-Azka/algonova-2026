package session

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"ai-tool-builder/functions/database"
)

// storedPurpose adalah isi kolom token.purpose untuk purpose yang tertulis di JWT.
func storedPurpose(claim string) string {
	if claim == "session" || claim == "refresh" {
		return database.PurposeLogin
	}
	return claim
}

// findToken memeriksa JWT dan mencocokkannya dengan baris token di Supabase.
// Username dan purpose diambil dari klaim JWT.
func findToken(raw string) (accountID, username, tokenType, purpose string, expired time.Time, ok bool, err error) {
	claims, exp, valid, err := parseJWT(raw)
	if err != nil {
		fmt.Println("err: ", err)
		return "", "", "", "", time.Time{}, false, err
	}
	if !valid {
		return "", "", "", "", exp, false, nil
	}

	hash := database.Sha256Hex(raw)
	q := url.Values{}
	q.Set("token_hash", "eq."+hash)
	q.Set("select", "account_id,token_type,purpose,expired_at,is_now_expired")
	data, status, err := database.SupabaseRequest("GET", "/rest/v1/token", q, nil)
	if err != nil {
		fmt.Println("err: ", err)
		return "", "", "", "", time.Time{}, false, err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal mencari token: %s", string(data))
		fmt.Println("err: ", err)
		return "", "", "", "", time.Time{}, false, err
	}
	var rows []struct {
		AccountID    string `json:"account_id"`
		TokenType    string `json:"token_type"`
		Purpose      string `json:"purpose"`
		ExpiredAt    string `json:"expired_at"`
		IsNowExpired bool   `json:"is_now_expired"`
	}
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		if err != nil {
			fmt.Println("err: ", err)
		}
		return "", "", "", "", time.Time{}, false, nil
	}
	if rows[0].AccountID != claims.Sub || rows[0].Purpose != storedPurpose(claims.Purpose) {
		return "", "", "", "", time.Time{}, false, nil
	}
	t, err := time.Parse(time.RFC3339, rows[0].ExpiredAt)
	if err != nil {
		fmt.Println("err: ", err)
		return "", "", "", "", time.Time{}, false, err
	}
	if rows[0].IsNowExpired {
		return rows[0].AccountID, claims.Username, rows[0].TokenType, claims.Purpose, t, false, nil
	}
	if t.Before(time.Now()) {
		return rows[0].AccountID, claims.Username, rows[0].TokenType, claims.Purpose, t, false, nil
	}
	return rows[0].AccountID, claims.Username, rows[0].TokenType, claims.Purpose, t, true, nil
}
