package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

// CoordinatorInput dikirim sebagai JSON bersama riwayat chat, brainstorming, dan research.
type CoordinatorInput struct {
	CurrentPrompt  string                       `json:"current_prompt"`
	ChatHistory    []types.ConversationTurn     `json:"chat_history"`
	ChatSummary    string                       `json:"chat_summary,omitempty"`
	Brainstormings []types.BrainstormingContext `json:"brainstormings"`
	Research       aitypes.ResearchResult       `json:"research"`
	// AllowQuestions false berarti Coordinator harus mengambil asumsi, bukan bertanya lagi.
	AllowQuestions   bool   `json:"allow_questions"`
	RetryInstruction string `json:"retry_instruction,omitempty"`
}

// ResearchQuestionInput berisi konteks untuk Coordinator menyusun tugas riset wajib.
type ResearchQuestionInput struct {
	CurrentPrompt  string                       `json:"current_prompt"`
	ChatHistory    []types.ConversationTurn     `json:"chat_history"`
	ChatSummary    string                       `json:"chat_summary,omitempty"`
	Brainstormings []types.BrainstormingContext `json:"brainstormings"`
}

type researchQuestionResponse struct {
	Query string `json:"query"`
}

// ResearchQuestion meminta Coordinator menentukan fokus pencarian web sebelum membuat rencana.
func ResearchQuestion(ctx context.Context, input ResearchQuestionInput) (string, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	raw, err := Complete(ctx, CoordinatorResearchPrompt(), string(inputJSON))
	if err != nil {
		return "", err
	}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	var response researchQuestionResponse
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		return "", fmt.Errorf("JSON fokus riset Coordinator tidak valid: %w", err)
	}
	response.Query = strings.TrimSpace(response.Query)
	if response.Query == "" {
		return "", fmt.Errorf("fokus riset Coordinator kosong")
	}
	return response.Query, nil
}

// planSchema adalah bentuk JSON yang diharapkan dari model.
// Dibuat fleksibel agar tetap bekerja bila model memakai nama field lain.
type planSchema struct {
	Summary    string            `json:"summary"`
	Reply      string            `json:"reply"`
	Approach   aitypes.Approach  `json:"approach"`
	Reason     string            `json:"reason"`
	Steps      []json.RawMessage `json:"steps"`
	Complexity *struct {
		NeedsDatabase bool   `json:"needs_database"`
		NeedsBackend  bool   `json:"needs_backend"`
		NeedsAI       bool   `json:"needs_ai"`
		Reason        string `json:"reason"`
	} `json:"complexity"`
	// Nama field alternatif yang sering dipakai model.
	ProjectName string   `json:"project_name"`
	Description string   `json:"description"`
	TechStack   []string `json:"tech_stack"`
	Features    []string `json:"features"`

	AdditionalFeatures []string `json:"additional_features"`
	Questions          []string `json:"questions"`
}

// parsePlan memvalidasi dan mengubah JSON model menjadi Plan.
func parsePlan(raw string) (aitypes.Plan, error) {
	raw = strings.TrimSpace(raw)
	// Hapus pembungkus markdown jika ada.
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var schema planSchema
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		return aitypes.Plan{}, err
	}

	// Ringkasan: ambil dari field yang tersedia.
	summary := schema.Summary
	if summary == "" {
		summary = schema.Description
	}
	if summary == "" {
		summary = schema.ProjectName
	}
	if summary == "" {
		return aitypes.Plan{}, fmt.Errorf("summary kosong")
	}

	// Langkah: terima array string atau array objek.
	steps := []string{}
	for _, r := range schema.Steps {
		var s string
		if err := json.Unmarshal(r, &s); err == nil {
			if strings.TrimSpace(s) != "" {
				steps = append(steps, s)
			}
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal(r, &obj); err == nil {
			title := ""
			if v, ok := obj["title"].(string); ok {
				title = v
			}
			desc := ""
			if v, ok := obj["description"].(string); ok {
				desc = v
			}
			if title == "" && desc == "" {
				// fallback: gunakan seluruh objek sebagai teks
				b, _ := json.Marshal(obj)
				steps = append(steps, string(b))
				continue
			}
			if desc != "" {
				steps = append(steps, title+": "+desc)
			} else {
				steps = append(steps, title)
			}
			continue
		}
		// bukan string maupun objek: simpan mentah
		steps = append(steps, string(r))
	}
	if len(steps) == 0 {
		// fallback: pakai features jika ada
		for _, f := range schema.Features {
			steps = append(steps, f)
		}
	}
	if len(steps) == 0 {
		return aitypes.Plan{}, fmt.Errorf("steps kosong")
	}

	// Kompleksitas: pakai dari model bila ada, selain itu deteksi.
	complexity := aitypes.Complexity{}
	if schema.Complexity != nil {
		complexity = aitypes.Complexity{
			NeedsDatabase: schema.Complexity.NeedsDatabase,
			NeedsBackend:  schema.Complexity.NeedsBackend,
			NeedsAI:       schema.Complexity.NeedsAI,
			Reason:        schema.Complexity.Reason,
		}
	}
	if complexity.Reason == "" {
		return aitypes.Plan{}, fmt.Errorf("alasan kompleksitas kosong")
	}
	if schema.Approach != aitypes.ApproachDirect && schema.Approach != aitypes.ApproachResearch && schema.Approach != aitypes.ApproachBrainstorming {
		return aitypes.Plan{}, fmt.Errorf("approach tidak valid")
	}
	if strings.TrimSpace(schema.Reason) == "" {
		return aitypes.Plan{}, fmt.Errorf("alasan approach kosong")
	}

	reply := schema.Reply
	if reply == "" {
		reply = "Rencana: " + summary + ". Saya lanjut menyiapkan draf kode berdasarkan kebutuhanmu."
	}

	plan := aitypes.Plan{
		Summary:    summary,
		Steps:      steps,
		Complexity: complexity,
		Approach:   schema.Approach,
		Reason:     schema.Reason,
		Reply:      reply,

		AdditionalFeatures: cleanList(schema.AdditionalFeatures),
		Questions:          cleanList(schema.Questions),
	}
	return plan, nil
}
