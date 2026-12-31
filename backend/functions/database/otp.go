package database

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// Isi kolom purpose di tabel email_otp dan token: satu kata yang menjelaskan tujuannya.
const (
	PurposeLogin  = "login"  // token: sesi masuk dan refresh
	PurposeVerify = "verify" // token dan OTP: verifikasi email
	PurposeReset  = "reset"  // token dan OTP: reset password
)

// SelectOTP membaca baris email_otp untuk satu tujuan. column adalah "account" atau "email".
func SelectOTP(purpose, column, id, fields string, out any) error {
	q := url.Values{}
	q.Set(column, "eq."+id)
	q.Set("purpose", "eq."+purpose)
	q.Set("select", fields)
	data, status, err := SupabaseRequest("GET", "/rest/v1/email_otp", q, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal membaca email_otp: %s", data)
	}
	return json.Unmarshal(data, out)
}

// SaveOTP mengubah baris email_otp untuk satu tujuan, atau membuatnya bila belum ada.
func SaveOTP(purpose, column, id string, exists bool, body map[string]any) error {
	method, q := "PATCH", url.Values{}
	if exists {
		q.Set(column, "eq."+id)
		q.Set("purpose", "eq."+purpose)
	} else {
		method = "POST"
		body[column], body["purpose"] = id, purpose
	}
	data, status, err := SupabaseRequest(method, "/rest/v1/email_otp", q, body)
	if err == nil && (status < 200 || status >= 300) {
		err = fmt.Errorf("gagal menulis email_otp: %s", data)
	}
	return err
}
