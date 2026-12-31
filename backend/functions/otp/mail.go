package otp

import (
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"ai-tool-builder/functions/common"
)

// sendOTPMail mengirim kode lewat SMTP dengan TLS (465) atau STARTTLS (587).
const otpTemplate = `
    <p>Hai, %[1]s!<br>Berikut adalah kode OTP anda untuk melakukan %[2]s:<br><p style="text-align:center;"><strong style="font-size:24px;letter-spacing:4px">%[3]s</strong></p></p><hr><p><strong>Peringatan!</strong><br>Kode OTP ini hanya berlaku dalam kurun waktu <strong>5 Menit.</strong><strong>Tolong abaikan email ini jika anda tidak ingin melakukan %[2]s!</strong></p> <br><p>WijakStudio</p>
`

func sendOTPMail(to, username, purpose, code string) error {
	host, port := common.GetEnv("SMTP_HOST"), common.GetEnv("SMTP_PORT")
	user, pass, from := common.GetEnv("SMTP_USER"), common.GetEnv("SMTP_PASS"), common.GetEnv("SMTP_FROM")
	if host == "" || port == "" || from == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}
	if a, err := mail.ParseAddress(to); err != nil || a.Address != to {
		return errors.New("alamat tujuan tidak valid")
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 10*time.Second)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	if port == "465" {
		conn = tls.Client(conn, cfg)
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if port != "465" {
		if err := c.StartTLS(cfg); err != nil {
			return err
		}
	}
	if user != "" {
		if err := c.Auth(smtp.PlainAuth("", user, pass, host)); err != nil {
			return err
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	body := fmt.Sprintf(otpTemplate, html.EscapeString(username), html.EscapeString(purpose), code)
	_, err = fmt.Fprintf(w, "From: WijakStudio <%s>\r\nTo: %s\r\nSubject: Kode OTP WijakStudio\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, time.Now().Format(time.RFC1123Z), strings.ReplaceAll(body, "\n", "\r\n"))
	if err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	_ = c.Quit()
	return nil
}
