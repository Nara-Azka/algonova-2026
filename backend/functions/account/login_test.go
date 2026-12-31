package account

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginCountsBeforePassword(t *testing.T) {
	hash, err := hashPassword("password-benar")
	if err != nil {
		t.Fatal(err)
	}
	// Jatah habis atau 42501: ditolak walau password benar. Jatah ada tapi password salah: 401.
	for _, c := range []struct {
		status          int
		reply, password string
		want            int
	}{{200, "false", "password-benar", 429}, {403, `{"code":"42501"}`, "password-benar", 503}, {200, "true", "salah", 401}} {
		db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/take_login_attempt") {
				w.WriteHeader(c.status)
				w.Write([]byte(c.reply))
				return
			}
			json.NewEncoder(w).Encode([]any{map[string]any{"account_id": "a1", "username": "budi", "password": map[string]any{"hashed_password": hash}}})
		}))
		t.Setenv("SUPABASE_URL", db.URL)
		t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")
		rec := httptest.NewRecorder()
		LoginAccount(nil, rec, httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"budi","password":"`+c.password+`"}`)))
		db.Close()
		if rec.Code != c.want {
			t.Fatal(c, rec.Code, rec.Body.String())
		}
	}
}
