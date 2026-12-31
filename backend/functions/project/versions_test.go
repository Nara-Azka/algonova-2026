package project

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"ai-tool-builder/types"
)

func TestRestoreVersion(t *testing.T) {
	var newCode, newVersion, updated map[string]any
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/project"):
			json.NewDecoder(r.Body).Decode(&updated)
			w.Write([]byte(`[{"project_id":"p1"}]`))
		case strings.HasSuffix(r.URL.Path, "/ai_result") && r.Method == "POST":
			json.NewDecoder(r.Body).Decode(&newVersion)
		case strings.HasSuffix(r.URL.Path, "/ai_result"):
			w.Write([]byte(`[{"version":"v1","code_id":"c1","created_at":"2026-12-25T10:00:00Z","ai_generated_code":{"project_id":"p1"}},{"version":"v2","code_id":"c2","created_at":"2026-12-25T11:00:00Z","ai_generated_code":{"project_id":"p1"}}]`))
		case strings.HasSuffix(r.URL.Path, "/ai_generated_code") && r.Method == "POST":
			json.NewDecoder(r.Body).Decode(&newCode)
			w.Write([]byte(`[{"generated_code_id":"c3"}]`))
		case strings.HasSuffix(r.URL.Path, "/ai_generated_code"):
			code := "<html><body>versi dua</body></html>"
			if strings.Contains(r.URL.RawQuery, "eq.c1") {
				code = "<html><body>versi satu</body></html>"
			}
			json.NewEncoder(w).Encode([]any{map[string]any{"code": code}})
		}
	}))
	defer db.Close()
	os.Setenv("SUPABASE_URL", db.URL)
	os.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")

	id := NewProjectID()
	call := func(st *types.Store, who string, version int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"version":`+string(rune('0'+version))+`}`))
		r.SetPathValue("id", id)
		r.Header.Set("X-Account-ID", who)
		w := httptest.NewRecorder()
		RestoreVersion(st, w, r)
		return w
	}
	fresh := func() *types.Store {
		p := NewProject("budi", id, "x")
		p.CodeID = "c2"
		return &types.Store{Projects: []types.Project{p}}
	}

	st := fresh()
	if w := call(st, "budi", 1); w.Code != 200 {
		t.Fatal("pemulihan versi 1 harus berhasil:", w.Code, w.Body.String())
	}
	p := st.Projects[0]
	if p.Code == nil || !strings.Contains(*p.Code, "versi satu") || len(p.Ver) != 2 {
		t.Fatalf("kode atau daftar versi salah: %+v", p.Ver)
	}
	if updated["current_code_id"] != "c1" || p.CodeID != "c1" {
		t.Fatal("project harus menunjuk kode versi lama:", updated)
	}
	if newCode != nil || newVersion != nil {
		t.Fatal("pemulihan tidak boleh menyalin kode atau membuat versi:", newCode, newVersion)
	}

	if w := call(fresh(), "ani", 1); w.Code != 404 {
		t.Fatal("akun lain harus ditolak:", w.Code)
	}
	if w := call(fresh(), "budi", 9); w.Code != 404 {
		t.Fatal("versi yang tidak ada harus 404:", w.Code)
	}
	busy := fresh()
	busy.Projects[0].Draft = &types.Draft{}
	if w := call(busy, "budi", 1); w.Code != 409 {
		t.Fatal("saat ada draf harus 409:", w.Code)
	}
	working := fresh()
	working.Projects[0].Process = "coordinator"
	if w := call(working, "budi", 1); w.Code != 409 {
		t.Fatal("saat AI bekerja harus 409:", w.Code)
	}
}
