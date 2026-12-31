package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Saat database menolak akses (42501), token tidak boleh diterima hanya dari klaim JWT.
func TestPermissionDeniedRejectsToken(t *testing.T) {
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"code":"42501","message":"permission denied for table token"}`))
	}))
	defer db.Close()
	t.Setenv("SUPABASE_URL", db.URL)
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")
	t.Setenv("JWT_SECRET", "rahasia-tes")

	raw, err := makeJWT("a1", "budi", "session", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, _, ok, err := findToken(raw); ok || err == nil {
		t.Fatal("42501 harus jadi error dan token ditolak")
	}
	req := httptest.NewRequest("GET", "/api/projects", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec := httptest.NewRecorder()
	WithSession(func(http.ResponseWriter, *http.Request) { t.Fatal("handler tidak boleh jalan") })(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal("harus 503, dapat", rec.Code)
	}
}
