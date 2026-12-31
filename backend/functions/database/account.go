package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"ai-tool-builder/types"
)

// isAccountVerified memeriksa kolom is_verified milik akun.
func IsAccountVerified(id string) (bool, error) {
	var rows []struct {
		IsVerified bool `json:"is_verified"`
	}
	if err := SelectOne("account", "account_id", id, "is_verified", &rows); err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return false, errors.New("akun tidak ditemukan")
	}
	return rows[0].IsVerified, nil
}

// Fungsi-fungsi database untuk auth

// createAccount menyimpan password di tabel password lebih dulu, lalu akun yang menunjuk
// ke baris itu lewat password_id. Kalau akun gagal dibuat, baris password dihapus lagi.
func CreateAccount(username, email, hashedPassword string) (string, error) {
	data, status, err := SupabaseRequest("POST", "/rest/v1/password", nil, map[string]any{"hashed_password": hashedPassword})
	if err == nil && (status < 200 || status >= 300) {
		err = fmt.Errorf("gagal menyimpan password: %s", string(data))
	}
	var pw []struct {
		PasswordID string `json:"password_id"`
	}
	if err == nil && (json.Unmarshal(data, &pw) != nil || len(pw) == 0) {
		err = fmt.Errorf("balasan password kosong: %s", string(data))
	}
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	undo := func() {
		q := url.Values{}
		q.Set("password_id", "eq."+pw[0].PasswordID)
		_, _, _ = SupabaseRequest("DELETE", "/rest/v1/password", q, nil)
	}

	body := map[string]any{
		"username":    username,
		"email":       email,
		"is_verified": false,
		"password_id": pw[0].PasswordID,
	}
	data, status, err = SupabaseRequest("POST", "/rest/v1/account", nil, body)
	if err == nil && (status < 200 || status >= 300) {
		err = fmt.Errorf("gagal membuat akun: %s", string(data))
	}
	var rows []types.Account
	if err == nil && (json.Unmarshal(data, &rows) != nil || len(rows) == 0) {
		err = fmt.Errorf("balasan akun kosong: %s", string(data))
	}
	if err != nil {
		fmt.Println("err: ", err)
		undo()
		return "", err
	}
	return rows[0].AccountID, nil
}

func getAccountIDByUsername(username string) (string, error) {
	q := url.Values{}
	q.Set("username", "eq."+username)
	q.Set("select", "account_id")
	data, status, err := SupabaseRequest("GET", "/rest/v1/account", q, nil)
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal mencari akun: %s", string(data))
		fmt.Println("err: ", err)
		return "", err
	}
	var rows []types.Account
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		if err == nil {
			err = fmt.Errorf("akun tidak ditemukan: %s", string(data))
		}
		fmt.Println("err: ", err)
		return "", err
	}
	return rows[0].AccountID, nil
}

func GetAccountByUsername(username string) (types.Account, error) {
	var account types.Account
	q := url.Values{}
	q.Set("username", "eq."+username)
	q.Set("select", "account_id,username,email,failed_login_count,login_failed_since,password_id,password(hashed_password)")
	data, status, err := SupabaseRequest("GET", "/rest/v1/account", q, nil)
	if err != nil {
		fmt.Println("err: ", err)
		return account, err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal mencari akun: %s", string(data))
		fmt.Println("err: ", err)
		return account, err
	}
	var rows []struct {
		types.Account
		Password struct {
			HashedPassword string `json:"hashed_password"`
		} `json:"password"`
	}
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		if err == nil {
			err = fmt.Errorf("akun tidak ditemukan: %s", username)
		}
		fmt.Println("err: ", err)
		return account, err
	}
	account = rows[0].Account
	account.HashedPassword = rows[0].Password.HashedPassword
	return account, nil
}

func updateAccountEmail(accountID, email string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	body := map[string]any{"email": email}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/account", q, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal memperbarui kontak: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

// TakeLoginAttempt menghitung satu percobaan login sebelum password diperiksa.
// false berarti jatah dalam satu jam terakhir sudah habis.
func TakeLoginAttempt(accountID string, limit int) (bool, error) {
	data, status, err := SupabaseRequest("POST", "/rest/v1/rpc/take_login_attempt", nil, map[string]any{"p_account": accountID, "p_limit": limit})
	if err != nil {
		return false, err
	}
	if status < 200 || status >= 300 {
		return false, fmt.Errorf("gagal menghitung percobaan login: %s", string(data))
	}
	var allowed *bool
	if err := json.Unmarshal(data, &allowed); err != nil {
		return false, err
	}
	if allowed == nil {
		return false, errors.New("balasan percobaan login kosong")
	}
	return *allowed, nil
}

func ResetAccountLoginFailures(accountID string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	body := map[string]any{
		"failed_login_count": 0,
		"login_failed_since": nil,
	}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/account", q, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal mereset percobaan login: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

func deleteAccount(accountID string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	data, status, err := SupabaseRequest("DELETE", "/rest/v1/account", q, nil)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal menghapus akun: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

// UpdatePassword mengganti hash password akun di tabel password.
func UpdatePassword(accountID, hashedPassword string) error {
	var acc []struct {
		PasswordID string `json:"password_id"`
	}
	if err := SelectOne("account", "account_id", accountID, "password_id", &acc); err != nil {
		return err
	}
	if len(acc) == 0 || acc[0].PasswordID == "" {
		return errors.New("akun atau password tidak ditemukan")
	}
	return WriteRow("PATCH", "password", "password_id", acc[0].PasswordID, map[string]any{
		"hashed_password": hashedPassword,
		"updated_at":      time.Now().UTC().Format(time.RFC3339Nano),
	})
}
