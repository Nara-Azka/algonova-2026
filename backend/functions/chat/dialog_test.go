package chat

import (
	"testing"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

func turn(decision string, pending ...string) types.ConversationTurn {
	t := types.ConversationTurn{User: types.ConversationUser{Chat: "x"}}
	if decision != "" {
		pid, rid := "plan-1", "riset-1"
		t.AI = &types.ConversationAI{Decision: decision, PendingFeatures: pending, PlanID: &pid, ResearchResultID: &rid}
	}
	return t
}

func TestReadDialogState(t *testing.T) {
	cases := []struct {
		name    string
		history []types.ConversationTurn
		phase   phase
		rounds  int
		pending int
	}{
		{"percakapan baru", []types.ConversationTurn{turn("")}, phaseFresh, 0, 0},
		{"menjawab tanya jawab", []types.ConversationTurn{turn("qna"), turn("")}, phaseAnsweringQnA, 1, 0},
		{"tiga tanya jawab berturut-turut", []types.ConversationTurn{turn("qna"), turn("qna"), turn("qna"), turn("")}, phaseAnsweringQnA, 3, 0},
		{"menjawab rencana", []types.ConversationTurn{turn("qna"), turn("plan_approval", "login", "mode gelap"), turn("")}, phaseAnsweringPlanApproval, 0, 2},
		{"setelah draf jadi, permintaan baru", []types.ConversationTurn{turn("qna"), turn("plan_approval"), turn("draft_ready"), turn("")}, phaseFresh, 0, 0},
		{"galat tidak mengulang tanya jawab", []types.ConversationTurn{turn("qna"), turn("chat"), turn("")}, phaseAnsweringQnA, 1, 0},
		{"galat tidak menghapus rencana yang menunggu", []types.ConversationTurn{turn("plan_approval", "a"), turn("chat"), turn("")}, phaseAnsweringPlanApproval, 0, 1},
		{"rencana brainstorming menunggu persetujuan", []types.ConversationTurn{turn("brainstorming"), turn("")}, phaseAnsweringPlanApproval, 0, 0},
	}
	for _, c := range cases {
		got := readDialogState(c.history)
		if got.Phase != c.phase || got.QnARounds != c.rounds || len(got.Pending) != c.pending {
			t.Errorf("%s: dapat %+v", c.name, got)
		}
	}
	got := readDialogState([]types.ConversationTurn{turn("plan_approval", "a"), turn("")})
	if got.PlanID == nil || *got.PlanID != "plan-1" || got.ResearchID == nil || *got.ResearchID != "riset-1" {
		t.Errorf("ID rencana atau riset tidak terbawa: %+v", got)
	}
}

func TestApplyApprovedFeatures(t *testing.T) {
	plan := aitypes.Plan{Steps: []string{"a"}, AdditionalFeatures: []string{"Login", "Mode gelap"}}
	out := applyApprovedFeatures(plan, []string{"Login"})
	if len(out.Steps) != 2 || out.Steps[1] != "Fitur tambahan yang disetujui pengguna: Login" || out.AdditionalFeatures != nil {
		t.Fatalf("%+v", out)
	}
	if len(plan.Steps) != 1 || len(plan.AdditionalFeatures) != 2 {
		t.Fatal("rencana asli tidak boleh berubah")
	}
	if none := applyApprovedFeatures(plan, nil); len(none.Steps) != 1 {
		t.Fatal("fitur yang tidak disetujui tidak boleh masuk")
	}
}
