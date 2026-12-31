package otp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/mail"
	"time"

	"ai-tool-builder/functions/common"
)

// Alamat API email transaksional Brevo (HTTPS, tidak memakai port SMTP).
var brevoURL = "https://api.brevo.com/v3/smtp/email"

var mailClient = &http.Client{Timeout: 20 * time.Second}

// sendOTPMail mengirim kode lewat API email Brevo.
const otpTemplate = `
    <p>Hai, %[1]s!<br>Berikut adalah kode OTP anda untuk melakukan %[2]s:<br><p style="text-align:center;"><strong style="font-size:24px;letter-spacing:4px">%[3]s</strong></p></p><hr><p><strong>Peringatan!</strong><br>Kode OTP ini hanya berlaku dalam kurun waktu <strong>5 Menit.</strong><strong>Tolong abaikan email ini jika anda tidak ingin melakukan %[2]s!</strong></p> <br><p>WijakStudio</p>
`

func sendOTPMail(to, username, purpose, code string) error {
	key, from := common.GetEnv("BREVO_API_KEY"), common.GetEnv("MAIL_FROM")
	if from == "" {
		from = common.GetEnv("SMTP_FROM") // nama lama, supaya .env yang ada tetap terpakai
	}
	if key == "" || from == "" {
		return errors.New("konfigurasi email belum lengkap (BREVO_API_KEY, MAIL_FROM)")
	}
	if a, err := mail.ParseAddress(to); err != nil || a.Address != to {
		return errors.New("alamat tujuan tidak valid")
	}
	payload, err := json.Marshal(map[string]any{
		"sender":      map[string]string{"name": "WijakStudio", "email": from},
		"to":          []map[string]string{{"email": to}},
		"subject":     "Kode OTP WijakStudio",
		"htmlContent": fmt.Sprintf(otpTemplate, html.EscapeString(username), html.EscapeString(purpose), code),
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, brevoURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := mailClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("API email menjawab %d: %s", res.StatusCode, detail)
	}
	return nil
}
