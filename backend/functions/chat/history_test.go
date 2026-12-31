package chat

import (
	"strings"
	"testing"
	"time"

	"ai-tool-builder/types"
)

func at(now time.Time, daysAgo int) string {
	return now.Add(-time.Duration(daysAgo) * 24 * time.Hour).Format(time.RFC3339)
}

func TestSlimHistory(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	pid, rid := "plan-1", "riset-1"
	old := types.ConversationTurn{At: at(now, 10), User: types.ConversationUser{Chat: "lama"},
		AI: &types.ConversationAI{Reply: "balasan lama", Decision: "qna", Summary: "RINGKASAN LAMA"}}
	recent := types.ConversationTurn{At: at(now, 1), User: types.ConversationUser{Chat: "baru"},
		AI: &types.ConversationAI{Reply: strings.Repeat("x", 3000), Decision: "plan_approval", PlanID: &pid, ResearchResultID: &rid, PendingFeatures: []string{"Login"}, Summary: "RINGKASAN BARU"}}
	current := types.ConversationTurn{At: at(now, 0), User: types.ConversationUser{Chat: "sekarang"}}

	summary, out := slimHistory([]types.ConversationTurn{old, recent, current}, now)
	if summary != "RINGKASAN BARU" {
		t.Fatal("harus memakai ringkasan terbaru:", summary)
	}
	if len(out) != 2 || out[0].User.Chat != "baru" || out[1].User.Chat != "sekarang" {
		t.Fatalf("giliran lewat 7 hari harus dibuang: %+v", out)
	}
	ai := out[0].AI
	if ai.PlanID != nil || ai.ResearchResultID != nil || ai.Summary != "" || out[0].At != "" {
		t.Fatal("ID, ringkasan, dan cap waktu harus dibuang:", ai)
	}
	if len([]rune(ai.Reply)) > replyMaxRunes+3 || len(ai.PendingFeatures) != 1 || ai.Decision != "plan_approval" {
		t.Fatal("balasan harus dipotong, keputusan dan fitur tetap:", len([]rune(ai.Reply)))
	}
	if out[1].AI != nil {
		t.Fatal("pesan sekarang tidak boleh punya AI")
	}
}

func TestSlimHistoryLimits(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	var turns []types.ConversationTurn
	for i := 0; i < 10; i++ { // giliran lama tanpa cap waktu tidak dibuang oleh jendela waktu
		turns = append(turns, types.ConversationTurn{User: types.ConversationUser{Chat: string(rune('a' + i))}, AI: &types.ConversationAI{Reply: "r", Decision: "draft_ready"}})
	}
	turns = append(turns, types.ConversationTurn{User: types.ConversationUser{Chat: "sekarang"}})
	summary, out := slimHistory(turns, now)
	if summary != "" || len(out) != historyMaxTurns+1 {
		t.Fatalf("maksimal %d giliran + pesan sekarang, dapat %d", historyMaxTurns, len(out))
	}
	if out[0].User.Chat != "e" || out[len(out)-1].User.Chat != "sekarang" {
		t.Fatalf("yang dipertahankan harus giliran terbaru: %+v", out)
	}
	if _, empty := slimHistory(nil, now); len(empty) != 0 {
		t.Fatal("riwayat kosong harus tetap kosong")
	}
}
