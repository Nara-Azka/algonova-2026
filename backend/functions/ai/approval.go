package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

// ApprovalDecision adalah hasil pembacaan jawaban pengguna atas rencana.
type ApprovalDecision string

const (
	// DecisionApprove: pengguna jelas setuju, kode boleh dibuat.
	DecisionApprove ApprovalDecision = "approve"
	// DecisionRevise: pengguna meminta perubahan, rencana disusun ulang.
	DecisionRevise ApprovalDecision = "revise"
	// DecisionClarify: jawaban belum jelas, pengguna ditanya lagi. Kode tidak dibuat.
	DecisionClarify ApprovalDecision = "clarify"
)

// ApprovalInput berisi rencana yang menunggu dan jawaban pengguna.
type ApprovalInput struct {
	CurrentPrompt    string                   `json:"current_prompt"`
	ChatHistory      []types.ConversationTurn `json:"chat_history"`
	ChatSummary      string                   `json:"chat_summary,omitempty"`
	Plan             aitypes.Plan             `json:"pending_plan"`
	PendingFeatures  []string                 `json:"pending_features"`
	RetryInstruction string                   `json:"retry_instruction,omitempty"`
}

// ApprovalResult adalah keputusan Coordinator atas jawaban pengguna.
type ApprovalResult struct {
	Decision         ApprovalDecision
	ApprovedFeatures []string
	Reply            string
	Questions        []string
}

// JudgeApproval meminta Coordinator membaca jawaban pengguna atas rencana.
func JudgeApproval(ctx context.Context, input ApprovalInput) (ApprovalResult, error) {
	var lastErr error
	for attempt := 0; attempt < maxQnAAttempts; attempt++ {
		inputJSON, err := json.Marshal(input)
		if err != nil {
			return ApprovalResult{}, err
		}
		raw, err := Complete(ctx, CoordinatorApprovalPrompt(), string(inputJSON))
		if err != nil {
			return ApprovalResult{}, err
		}
		result, err := parseApproval(raw, input.PendingFeatures)
		if err == nil {
			return result, nil
		}
		lastErr = err
		input.RetryInstruction = "Jawaban sebelumnya ditolak: " + err.Error() + ". Keluarkan hanya JSON valid sesuai skema."
	}
	return ApprovalResult{}, lastErr
}

// matchFeature mencocokkan teks dari model dengan salah satu fitur yang sedang ditanyakan.
func matchFeature(candidate string, pending []string) (string, bool) {
	c := strings.ToLower(strings.TrimSpace(candidate))
	if c == "" {
		return "", false
	}
	for _, p := range pending {
		if strings.ToLower(strings.TrimSpace(p)) == c {
			return p, true
		}
	}
	for _, p := range pending {
		pl := strings.ToLower(strings.TrimSpace(p))
		if strings.Contains(pl, c) || strings.Contains(c, pl) {
			return p, true
		}
	}
	return "", false
}

// parseApproval memvalidasi keputusan. Fitur yang tidak ada di daftar yang ditanyakan diabaikan,
// jadi model tidak bisa menyetujui fitur atas nama pengguna.
func parseApproval(raw string, pending []string) (ApprovalResult, error) {
	var schema struct {
		Decision         string   `json:"decision"`
		ApprovedFeatures []string `json:"approved_features"`
		Reply            string   `json:"reply"`
		Questions        []any    `json:"questions"`
	}
	if err := json.Unmarshal([]byte(unwrapJSONFence(raw)), &schema); err != nil {
		return ApprovalResult{}, fmt.Errorf("JSON keputusan tidak valid: %w", err)
	}
	result := ApprovalResult{
		Decision: ApprovalDecision(strings.ToLower(strings.TrimSpace(schema.Decision))),
		Reply:    strings.TrimSpace(schema.Reply),
	}
	switch result.Decision {
	case DecisionApprove:
		seen := map[string]bool{}
		for _, f := range schema.ApprovedFeatures {
			if m, ok := matchFeature(f, pending); ok && !seen[m] {
				seen[m] = true
				result.ApprovedFeatures = append(result.ApprovedFeatures, m)
			}
		}
	case DecisionRevise:
	case DecisionClarify:
		result.Questions = extractQuestions(schema.Questions)
		if len(result.Questions) == 0 {
			return ApprovalResult{}, fmt.Errorf("clarify tanpa pertanyaan")
		}
	default:
		return ApprovalResult{}, fmt.Errorf("decision tidak valid: %q", schema.Decision)
	}
	return result, nil
}
