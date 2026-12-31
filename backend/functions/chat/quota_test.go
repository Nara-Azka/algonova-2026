package chat

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-tool-builder/types"
)

const testProjectID = "11111111-1111-4111-8111-111111111111"

// runChat mengirim satu chat ke backend dengan Supabase dan model AI tiruan.
// Riwayatnya berisi rencana yang menunggu persetujuan.
func runChat(t *testing.T, quota map[string]string) (*httptest.ResponseRecorder, *types.Store, *int) {
	t.Helper()
	aiCalls := 0
	decision := "approve"
	if quota["research"] != "" {
		decision = "revise" // minta ubah rencana, jadi riset ulang
	}
	turns := []types.ConversationTurn{{User: types.ConversationUser{Chat: "buat toko"},
		AI: &types.ConversationAI{Reply: "rencana", Decision: "plan_approval", PlanID: new(string)}}}
	*turns[0].AI.PlanID = "plan-1"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/take_ai_quota"):
			var in map[string]any
			json.Unmarshal(body, &in)
			reply := quota[in["p_kind"].(string)]
			if reply == "42501" {
				w.WriteHeader(403)
				reply = `{"code":"42501"}`
			}
			w.Write([]byte(reply))
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			aiCalls++
			w.Write([]byte(`{"choices":[{"message":{"content":"{\"decision\":\"` + decision + `\",\"approved_features\":[],\"enough\":true,\"theme\":\"toko\",\"main_color\":\"biru\",\"mechanism\":\"pesan\"}"}}]}`))
		case strings.HasSuffix(r.URL.Path, "/plan"):
			w.Write([]byte(`[{"planning":"{\"summary\":\"toko\",\"approach\":\"direct\",\"steps\":[\"buat\"]}"}]`))
		case strings.HasSuffix(r.URL.Path, "/conversation") && r.Method == "GET":
			json.NewEncoder(w).Encode([]map[string]any{{"chat": turns}})
		default:
			w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("SUPABASE_URL", srv.URL)
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "k")
	t.Setenv("COORDINATOR_API_BASE", srv.URL)
	t.Setenv("COORDINATOR_API_KEY", "k")
	t.Setenv("COORDINATOR_MODEL", "m")

	st := &types.Store{Projects: []types.Project{{ID: testProjectID, AccountID: "a1", ProjectName: "project-a", ConversationID: "c1",
		ConversationTurns: append([]types.ConversationTurn(nil), turns...)}}}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"text":"setuju"}`))
	req.SetPathValue("id", testProjectID)
	req.Header.Set("X-Account-ID", "a1")
	rec := httptest.NewRecorder()
	SendChat(st, rec, req)
	return rec, st, &aiCalls
}

func TestChatQuotaStopsBeforeAI(t *testing.T) {
	for reply, want := range map[string]int{"false": 429, "42501": 503} {
		rec, st, calls := runChat(t, map[string]string{"chat": reply})
		p := st.Projects[0]
		if rec.Code != want || *calls != 0 || len(p.Msgs) != 0 || len(p.ConversationTurns) != 1 || p.Process != "" {
			t.Fatal(reply, rec.Code, *calls, p)
		}
	}
}

func TestCodeQuotaKeepsPlanPending(t *testing.T) {
	for reply, want := range map[string]string{"false": "Batas 10", "42501": "Gagal memeriksa"} {
		rec, st, _ := runChat(t, map[string]string{"chat": "true", "code": reply})
		st.Mu.Lock()
		p := st.Projects[0]
		ai := p.ConversationTurns[1].AI
		if rec.Code != 200 || ai == nil || !strings.HasPrefix(ai.Reply, want) || p.Draft != nil || p.Process != "" {
			t.Fatal(reply, rec.Code, rec.Body.String())
		}
		state := readDialogState(p.ConversationTurns)
		st.Mu.Unlock()
		if state.Phase != phaseAnsweringPlanApproval || state.PlanID == nil || *state.PlanID != "plan-1" {
			t.Fatal("rencana harus tetap menunggu persetujuan", state)
		}
	}
}

func TestResearchQuotaKeepsPhase(t *testing.T) {
	for reply, want := range map[string]string{"false": "Batas 25", "42501": "Gagal memeriksa batas riset"} {
		rec, st, calls := runChat(t, map[string]string{"chat": "true", "research": reply})
		p := st.Projects[0]
		ai := p.ConversationTurns[1].AI
		// Hanya dua panggilan AI: membaca jawaban rencana dan mengecek kecukupan. Riset tidak jalan.
		if rec.Code != 200 || ai == nil || !strings.HasPrefix(ai.Reply, want) || *calls != 2 || p.Process != "" {
			t.Fatal(reply, rec.Code, *calls, rec.Body.String())
		}
		if state := readDialogState(p.ConversationTurns); state.Phase != phaseAnsweringPlanApproval {
			t.Fatal("tahap percakapan tidak boleh berubah", state)
		}
	}
}
