package account

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"ai-tool-builder/functions/database"
)

const (
	pbkdf2Iterations = 600000
	pbkdf2KeyLen     = 32
	pbkdf2SaltLen    = 16
)

// hashPassword membuat hash PBKDF2-HMAC-SHA256 dengan salt acak.
func hashPassword(password string) (string, error) {
	salt := make([]byte, pbkdf2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	return fmt.Sprintf(
		"pbkdf2-sha256$%d$%s$%s",
		pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// checkPassword mencocokkan password dengan hash tersimpan.
// Hash sha256 lama (hex) masih diterima agar akun lama tidak terkunci.
func checkPassword(stored, password string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) == 4 && parts[0] == "pbkdf2-sha256" {
		iter, err := strconv.Atoi(parts[1])
		if err != nil {
			fmt.Println("err: ", err)
			return false
		}
		salt, err := base64.RawStdEncoding.DecodeString(parts[2])
		if err != nil {
			fmt.Println("err: ", err)
			return false
		}
		want, err := base64.RawStdEncoding.DecodeString(parts[3])
		if err != nil {
			fmt.Println("err: ", err)
			return false
		}
		got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
		if err != nil {
			fmt.Println("err: ", err)
			return false
		}
		return subtle.ConstantTimeCompare(got, want) == 1
	}
	return subtle.ConstantTimeCompare([]byte(database.Sha256Hex(password)), []byte(stored)) == 1
}
