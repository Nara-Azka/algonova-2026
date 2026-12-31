package database

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

func Sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func hexEncode(b [32]byte) string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, 64)
	for i := 0; i < 32; i++ {
		out[i*2] = hexdigits[b[i]>>4]
		out[i*2+1] = hexdigits[b[i]&0x0f]
	}
	return string(out)
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		fmt.Println("err: ", err)
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CreateToken mencatat token. purpose adalah tujuannya: login, verify, atau reset.
func CreateToken(accountID, tokenType, purpose, rawToken string, expiry time.Duration) error {
	hash := Sha256Hex(rawToken)
	expiredAt := time.Now().UTC().Add(expiry).Format(time.RFC3339)
	body := map[string]any{
		"account_id":     accountID,
		"token_type":     tokenType,
		"purpose":        purpose,
		"token_hash":     hash,
		"expired_at":     expiredAt,
		"is_now_expired": false,
	}
	if purpose == PurposeReset {
		body["verified_at"] = time.Now().UTC().Format(time.RFC3339) // dibuat setelah OTP benar
	}
	data, status, err := SupabaseRequest("POST", "/rest/v1/token", nil, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal membuat token: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

// updateToken mengganti token (JWT baru) dan memperpanjang masa aktif baris token yang sama.
func updateToken(oldRaw, newRaw string, expiry time.Duration) error {
	oldHash := Sha256Hex(oldRaw)
	q := url.Values{}
	q.Set("token_hash", "eq."+oldHash)
	expiredAt := time.Now().UTC().Add(expiry).Format(time.RFC3339)
	body := map[string]any{
		"token_hash":     Sha256Hex(newRaw),
		"expired_at":     expiredAt,
		"is_now_expired": false,
	}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/token", q, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal memperbarui token: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

func DeactivateTokens(accountID string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	body := map[string]any{"is_now_expired": true}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/token", q, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal menonaktifkan token: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

// ConsumeToken mematikan token yang masih aktif. true hanya untuk pemanggil pertama.
func ConsumeToken(raw string) (bool, error) {
	q := url.Values{}
	q.Set("token_hash", "eq."+Sha256Hex(raw))
	q.Set("is_now_expired", "eq.false")
	q.Set("expired_at", "gt."+time.Now().UTC().Format(time.RFC3339))
	q.Set("select", "token_id")
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/token", q, map[string]any{"is_now_expired": true})
	if err != nil {
		return false, err
	}
	if status < 200 || status >= 300 {
		return false, fmt.Errorf("gagal memakai token: %s", string(data))
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return false, err
	}
	return len(rows) == 1, nil
}
