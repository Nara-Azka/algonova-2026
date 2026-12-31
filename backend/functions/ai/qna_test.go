package ai

import (
	"strings"
	"testing"

	aitypes "ai-tool-builder/types/ai"
)

func TestParseQnA(t *testing.T) {
	if _, err := parseQnA(`{"reply":"hai","questions":[]}`); err == nil {
		t.Fatal("tanpa pertanyaan harus ditolak")
	}
	if _, err := parseQnA(`{"reply":"hai","questions":["  ",""]}`); err == nil {
		t.Fatal("pertanyaan kosong harus ditolak")
	}
	r, err := parseQnA("```json\n{\"reply\":\"hai\",\"questions\":[\"A?\",\"a?\",{\"question\":\"B?\"},\"C?\",\"D?\",\"E?\"]}\n```")
	if err != nil || len(r.Questions) != 4 || r.Questions[1] != "B?" {
		t.Fatal(r, err)
	}
	out := FormatQuestions(r)
	if !strings.Contains(out, "1. A?") || !strings.Contains(out, "4. D?") {
		t.Fatal(out)
	}
}

func TestParseSufficiency(t *testing.T) {
	enough, _, err := parseSufficiency(`{"enough":true,"reply":"","questions":[]}`)
	if err != nil || !enough {
		t.Fatal(enough, err)
	}
	if _, _, err := parseSufficiency(`{"enough":false,"questions":[]}`); err == nil {
		t.Fatal("enough false tanpa pertanyaan harus ditolak")
	}
	if _, _, err := parseSufficiency(`{"reply":"x"}`); err == nil {
		t.Fatal("tanpa enough dan tanpa pertanyaan harus ditolak")
	}
	enough, r, err := parseSufficiency(`{"enough":false,"reply":"Belum jelas","questions":["Untuk siapa?"]}`)
	if err != nil || enough || len(r.Questions) != 1 {
		t.Fatal(enough, r, err)
	}
}

func TestParseApproval(t *testing.T) {
	pending := []string{"Login", "Mode gelap"}
	r, err := parseApproval(`{"decision":"approve","approved_features":["login","Fitur siluman"],"reply":""}`, pending)
	if err != nil || r.Decision != DecisionApprove || len(r.ApprovedFeatures) != 1 || r.ApprovedFeatures[0] != "Login" {
		t.Fatal(r, err)
	}
	if _, err := parseApproval(`{"decision":"clarify","questions":[]}`, pending); err == nil {
		t.Fatal("clarify tanpa pertanyaan harus ditolak")
	}
	if _, err := parseApproval(`{"decision":"mungkin"}`, pending); err == nil {
		t.Fatal("decision tidak dikenal harus ditolak")
	}
	if r, err := parseApproval(`{"decision":"REVISE"}`, nil); err != nil || r.Decision != DecisionRevise {
		t.Fatal(r, err)
	}
}

func TestPlanQuestionsAndFeatures(t *testing.T) {
	raw := `{"summary":"toko","steps":["a"],"approach":"direct","reason":"r","complexity":{"reason":"x"},"reply":"ok","additional_features":["Login"," ","login","Mode gelap"],"questions":["Warna?"]}`
	p, err := parsePlan(raw)
	if err != nil || len(p.AdditionalFeatures) != 2 || len(p.Questions) != 1 {
		t.Fatal(p, err)
	}
	txt := FormatPlanApproval(aitypes.Plan{Summary: "toko", Steps: []string{"Buat header"}, AdditionalFeatures: p.AdditionalFeatures})
	for _, want := range []string{"Rencana: toko", "1. Buat header", "TIDAK dikerjakan kecuali kamu setujui", "1. Login", "Kode belum dibuat"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("tidak ada %q di:\n%s", want, txt)
		}
	}
}
