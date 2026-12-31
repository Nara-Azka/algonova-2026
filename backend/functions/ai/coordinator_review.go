package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

type CoordinatorCodeReviewInput struct {
	CurrentPrompt  string                       `json:"current_prompt"`
	ChatHistory    []types.ConversationTurn     `json:"chat_history"`
	ChatSummary    string                       `json:"chat_summary,omitempty"`
	Brainstormings []types.BrainstormingContext `json:"brainstormings"`
	Plan           aitypes.Plan                 `json:"plan"`
	Code           string                       `json:"code"`
}

type CoordinatorCodeReview struct {
	Approved bool   `json:"approved"`
	Feedback string `json:"feedback"`
	Reply    string `json:"reply"`
}

// ReviewGeneratedCode meminta Coordinator memeriksa apakah hasil Code Specialist melenceng dari kebutuhan.
func ReviewGeneratedCode(ctx context.Context, input CoordinatorCodeReviewInput) (CoordinatorCodeReview, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return CoordinatorCodeReview{}, err
	}
	raw, err := Complete(ctx, CoordinatorCodeReviewPrompt(), string(inputJSON))
	if err != nil {
		fmt.Println("err (from COORDINATOR code review): ", err)
		return CoordinatorCodeReview{}, err
	}
	var result CoordinatorCodeReview
	if err := unmarshalAIJSON(raw, &result); err != nil {
		return CoordinatorCodeReview{}, fmt.Errorf("hasil JSON review Coordinator tidak valid: %w", err)
	}
	result.Feedback = strings.TrimSpace(result.Feedback)
	result.Reply = strings.TrimSpace(result.Reply)
	if !result.Approved && result.Feedback == "" {
		result.Feedback = "Draf belum cukup cocok dengan kebutuhan pengguna."
	}
	return result, nil
}

func unmarshalAIJSON(raw string, target any) error {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	return json.Unmarshal([]byte(strings.TrimSpace(raw)), target)
}
