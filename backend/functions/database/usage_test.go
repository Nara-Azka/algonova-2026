package database

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTakeQuota(t *testing.T) {
	var sent map[string]any
	status, reply := 200, "true"
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/rpc/take_ai_quota" {
			t.Error("alamat salah:", r.URL.Path)
		}
		sent = nil
		json.NewDecoder(r.Body).Decode(&sent)
		w.WriteHeader(status)
		w.Write([]byte(reply))
	}))
	defer db.Close()
	t.Setenv("SUPABASE_URL", db.URL)
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")

	if ok, err := TakeChatQuota("a1"); !ok || err != nil || sent["p_kind"] != "chat" || sent["p_limit"] != 50.0 || sent["p_account"] != "a1" {
		t.Fatal(ok, err, sent)
	}
	reply = "false"
	if ok, err := TakeCodeQuota("a1"); ok || err != nil || sent["p_kind"] != "code" || sent["p_limit"] != 10.0 {
		t.Fatal(ok, err, sent)
	}
	reply = "null"
	if ok, err := TakeChatQuota("a1"); ok || err == nil {
		t.Fatal("balasan kosong harus jadi error")
	}
	// 42501 (izin ditolak) harus jadi error, bukan sukses.
	status, reply = 403, `{"code":"42501","message":"permission denied"}`
	if ok, err := TakeChatQuota("a1"); ok || err == nil {
		t.Fatal("42501 harus jadi error")
	}
	if _, got, _ := SupabaseRequest("GET", "/rest/v1/rpc/take_ai_quota", nil, nil); got != 403 {
		t.Fatal("status 42501 harus diteruskan apa adanya, dapat", got)
	}
	if err := WriteRow("POST", "rpc/take_ai_quota", "", "", map[string]any{}); err == nil {
		t.Fatal("penulisan yang ditolak 42501 harus gagal")
	}
}
