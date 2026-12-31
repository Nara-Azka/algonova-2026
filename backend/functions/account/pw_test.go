package account

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/otp"
)

func TestPasswordAndResend(t *testing.T) {
	pw := map[string]any{"password_id": "p1", "hashed_password": "HASH", "reset_password_count": float64(0)}
	var otpRow, accountBody map[string]any
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case strings.HasSuffix(p, "/password"):
			if r.Method == "PATCH" {
				json.NewDecoder(r.Body).Decode(&pw)
			} else {
				json.NewEncoder(w).Encode([]any{pw})
			}
		case strings.HasSuffix(p, "/account"):
			if r.Method == "POST" {
				json.NewDecoder(r.Body).Decode(&accountBody)
				json.NewEncoder(w).Encode([]any{map[string]any{"account_id": "a1"}})
			} else if strings.Contains(r.URL.Query().Get("select"), "password(") {
				json.NewEncoder(w).Encode([]any{map[string]any{"account_id": "a1", "username": "u", "password_id": "p1", "password": map[string]any{"hashed_password": "HASH"}}})
			} else {
				json.NewEncoder(w).Encode([]any{map[string]any{"account_id": "a1", "username": "u", "email": "n@x.com", "is_verified": false, "password_id": "p1"}})
			}
		case strings.HasSuffix(p, "/email_otp"):
			switch {
			case r.Method == "GET" && otpRow == nil:
				w.Write([]byte("[]"))
			case r.Method == "GET":
				json.NewEncoder(w).Encode([]any{otpRow})
			default:
				if otpRow == nil {
					otpRow = map[string]any{}
				}
				json.NewDecoder(r.Body).Decode(&otpRow)
			}
		}
	}))
	os.Setenv("SUPABASE_URL", db.URL)
	os.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")
	os.Setenv("OTP_HMAC_SECRET", strings.Repeat("s", 32))

	id, err := database.CreateAccount("u", "n@x.com", "HASH")
	if err != nil || id != "a1" || accountBody["password_id"] != "p1" || accountBody["hashed_password"] != nil {
		t.Fatal(id, err, accountBody)
	}
	acc, err := database.GetAccountByUsername("u")
	if err != nil || acc.HashedPassword != "HASH" {
		t.Fatal("hash tidak terbaca:", acc, err)
	}
	var codes []int
	for i := 0; i < 4; i++ {
		a, _ := otp.GetOTPAccount("a1")
		_, s := otp.SendOTP(a)
		codes = append(codes, s)
	}
	t.Log("kirim:", codes, "DB:", otpRow["resend_otp_count"])
	if otpRow["resend_otp_count"] != float64(3) || codes[3] != 429 {
		t.Fatal("batas kirim ulang salah")
	}
	var resets []bool
	for i := 0; i < 4; i++ {
		ok, _, err := takePasswordReset("a1")
		if err != nil {
			t.Fatal(err)
		}
		resets = append(resets, ok)
	}
	t.Log("reset:", resets, "DB:", pw["reset_password_count"])
	if !(resets[0] && resets[1] && resets[2] && !resets[3]) {
		t.Fatal("batas reset salah")
	}
}
