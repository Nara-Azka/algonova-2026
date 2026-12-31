package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ai-tool-builder/functions/common"
)

// jwtClaims adalah isi (payload) JWT WijakStudio.
type jwtClaims struct {
	Sub      string `json:"sub"`
	Username string `json:"username"`
	Email    string `json:"email,omitempty"` // hanya token session dan refresh
	Purpose  string `json:"purpose"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

func jwtSecret() []byte {
	return []byte(common.GetEnv("JWT_SECRET"))
}

// makeJWT membuat JWT HS256 berisi uuid akun (sub), username, purpose, iat, dan exp.
func makeJWT(accountID, username, purpose string, expiry time.Duration, email ...string) (string, error) {
	return makeJWTUntil(accountID, username, purpose, time.Now().UTC().Add(expiry), email...)
}

// makeJWTUntil membuat JWT dengan waktu kedaluwarsa absolut.
func makeJWTUntil(accountID, username, purpose string, expiresAt time.Time, email ...string) (string, error) {
	secret := jwtSecret()
	if len(secret) == 0 {
		err := fmt.Errorf("JWT_SECRET belum diisi")
		fmt.Println("err: ", err)
		return "", err
	}

	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	now := time.Now().UTC()
	claims := jwtClaims{
		Sub:      accountID,
		Username: username,
		Purpose:  purpose,
		Iat:      now.Unix(),
		Exp:      expiresAt.UTC().Unix(),
	}
	if len(email) > 0 {
		claims.Email = email[0]
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)

	input := header + "." + payload
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(input))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return input + "." + signature, nil
}

// parseJWT memeriksa tanda tangan dan masa berlaku JWT.
// ok=false jika format salah, tanda tangan salah, atau sudah kedaluwarsa.
func parseJWT(raw string) (jwtClaims, time.Time, bool, error) {
	var claims jwtClaims
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return claims, time.Time{}, false, nil
	}

	secret := jwtSecret()
	if len(secret) == 0 {
		err := fmt.Errorf("JWT_SECRET belum diisi")
		fmt.Println("err: ", err)
		return claims, time.Time{}, false, err
	}

	input := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(input))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return claims, time.Time{}, false, nil
	}

	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		fmt.Println("err: ", err)
		return claims, time.Time{}, false, nil
	}
	if err := json.Unmarshal(data, &claims); err != nil {
		fmt.Println("err: ", err)
		return claims, time.Time{}, false, nil
	}

	exp := time.Unix(claims.Exp, 0).UTC()
	if claims.Sub == "" || !exp.After(time.Now()) {
		return claims, exp, false, nil
	}
	return claims, exp, true, nil
}
