package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	aitypes "ai-tool-builder/types/ai"
)

// CodeSpecialistInput membawa ringkasan Coordinator, kode saat ini, dan umpan balik revisi.
type CodeSpecialistInput struct {
	Plan             *aitypes.Plan `json:"plan"`
	CurrentCode      *string       `json:"current_code,omitempty"`
	RevisionFeedback string        `json:"revision_feedback,omitempty"`
}

// CodeMock membuat kode HTML tiruan dari prompt/plan (fallback tanpa LLM).
func CodeMock(prompt string, plan *aitypes.Plan, currentCode *string) string {
	kind := PickTemplate(prompt)
	title := prompt
	if plan != nil && plan.Summary != "" {
		title = plan.Summary
	}
	if len(title) > 60 {
		title = title[:60]
	}
	return TemplateCode(kind, title)
}

// GenerateCodeSpecialist meminta Code Specialist membuat dan memeriksa HTML sebelum mengembalikannya.
func GenerateCodeSpecialist(ctx context.Context, input CodeSpecialistInput) (string, error) {
	key := envOr("CODE_SPECIALIST_API_KEY", envOr("CODER_API_KEY", os.Getenv("GEMINI_API_KEY")))
	if key == "" {
		key = os.Getenv("ZAI_API_KEY")
	}
	if key == "" {
		return "", fmt.Errorf("kunci Code Specialist belum diisi (CODE_SPECIALIST_API_KEY, GEMINI_API_KEY, atau ZAI_API_KEY)")
	}
	base := envOr("CODE_SPECIALIST_API_BASE", envOr("CODER_API_BASE", "https://generativelanguage.googleapis.com/v1beta/openai"))
	model := envOr("CODE_SPECIALIST_MODEL", envOr("CODER_MODEL", ""))
	if model == "" {
		return "", fmt.Errorf("CODE_SPECIALIST_MODEL belum diisi")
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	systemPrompt := CodeSpecialistPrompt() + codeNote(ctx)

	var raw string
	if strings.Contains(base, "generativelanguage.googleapis.com") {
		raw, err = completeWithFallback(ctx, model, "CODE_SPECIALIST_FALLBACK_MODELS", key, systemPrompt, string(inputJSON), false)
	} else {
		raw, err = completeRaw(ctx, base, model, key, systemPrompt, string(inputJSON), false)
	}
	if err != nil {
		return "", err
	}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```html")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("Code Specialist mengembalikan kode kosong")
	}
	return raw, nil
}
