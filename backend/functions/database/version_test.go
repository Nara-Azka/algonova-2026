package database

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestVersions(t *testing.T) {
	var posted map[string]any
	var gotQuery string
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/ai_result") && r.Method == "POST":
			json.NewDecoder(r.Body).Decode(&posted)
		case strings.HasSuffix(r.URL.Path, "/ai_result"):
			gotQuery = r.URL.RawQuery
			w.Write([]byte(`[{"version":"v1","code_id":"c1","created_at":"2026-12-25T10:00:00+00:00","ai_generated_code":{"project_id":"pa"}},{"version":"v2","code_id":"c2","created_at":"2026-12-25T11:00:00+00:00","ai_generated_code":{"project_id":"pb"}}]`))
		case strings.HasSuffix(r.URL.Path, "/ai_generated_code"):
			w.Write([]byte(`[{"code":"<html>x</html>"}]`))
		}
	}))
	defer db.Close()
	os.Setenv("SUPABASE_URL", db.URL)
	os.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")

	if err := CreateVersion("a1", "v3", "c3"); err != nil || posted["version"] != "v3" || posted["code_id"] != "c3" || posted["account_id"] != "a1" {
		t.Fatal(err, posted)
	}
	recs, err := ListVersions("a1", "pa")
	if err != nil || len(recs) != 2 || recs[1].CodeID != "c2" || recs[1].ProjectID != "pb" {
		t.Fatal(recs, err)
	}
	if !strings.Contains(gotQuery, "ai_generated_code.project_id=eq.pa") || !strings.Contains(gotQuery, "order=created_at.asc") {
		t.Fatal("filter proyek atau urutan tidak terkirim:", gotQuery)
	}
	if _, err := ListVersions("a1", ""); err != nil || strings.Contains(gotQuery, "ai_generated_code.project_id=") {
		t.Fatal("tanpa nama proyek tidak boleh memfilter:", gotQuery)
	}
	if code, err := GetCodeByID("a1", "c1"); err != nil || code != "<html>x</html>" {
		t.Fatal(code, err)
	}
}
