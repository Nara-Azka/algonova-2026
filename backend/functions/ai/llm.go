package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	aitypes "ai-tool-builder/types/ai"
)

var httpClient = &http.Client{
	Timeout: 60 * time.Second,
}

type chatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string            `json:"model"`
	Messages       []chatTurn        `json:"messages"`
	ResponseFormat map[string]string `json:"response_format,omitempty"`
	Tools          []any             `json:"tools,omitempty"`
	ToolChoice     string            `json:"tool_choice,omitempty"`
	Temperature    float64           `json:"temperature"`
}

type chatChoice struct {
	Message chatTurn `json:"message"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// completeRaw memanggil endpoint chat completions generik.
func completeRaw(ctx context.Context, base, model, key, systemPrompt, userPrompt string, jsonMode bool) (string, error) {
	reqBody := chatRequest{
		Model: model,
		Messages: []chatTurn{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0.2,
	}
	if jsonMode {
		reqBody.ResponseFormat = map[string]string{"type": "json_object"}
	}
	raw, _ := json.Marshal(reqBody)

	url := strings.TrimRight(base, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, buf.String())
	}
	var cr chatResponse
	if err := json.Unmarshal(buf.Bytes(), &cr); err != nil {
		return "", err
	}
	if len(cr.Choices) == 0 {
		return "", fmt.Errorf("balasan kosong")
	}
	return cr.Choices[0].Message.Content, nil
}

// Complete memanggil model coordinator dan mengembalikan teks mentah.
func Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if strings.Contains(userPrompt, `"chat_summary"`) {
		systemPrompt += historyNote
	}
	systemPrompt += coordinatorNote(ctx)
	key := envOr("COORDINATOR_API_KEY", os.Getenv("GEMINI_API_KEY"))
	if key == "" {
		key = os.Getenv("ZAI_API_KEY")
	}
	if key == "" {
		return "", fmt.Errorf("kunci API coordinator belum diisi")
	}
	base := envOr("COORDINATOR_API_BASE", "https://generativelanguage.googleapis.com/v1beta/openai")
	model := envOr("COORDINATOR_MODEL", "")
	if model == "" {
		return "", fmt.Errorf("COORDINATOR_MODEL belum diisi")
	}
	if strings.Contains(base, "generativelanguage.googleapis.com") {
		return completeWithFallback(ctx, model, "COORDINATOR_FALLBACK_MODELS", key, systemPrompt, userPrompt, true)
	}
	return completeRaw(ctx, base, model, key, systemPrompt, userPrompt, true)
}

// Coordinate menyusun rencana dengan retry maksimal 2 kali bila JSON salah.
func Coordinate(ctx context.Context, input CoordinatorInput) (aitypes.Plan, int, error) {
	systemPrompt := CoordinatorPrompt()
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return aitypes.Plan{}, 0, err
	}
	userPrompt := string(inputJSON)

	retries := 0
	var lastErr error
	for attempt := 0; attempt <= 2; attempt++ {
		raw, err := Complete(ctx, systemPrompt, userPrompt)
		if err != nil {
			fmt.Println("err (from COORDINATOR): ", err)
			return aitypes.Plan{}, retries, err
		}
		plan, err := parsePlan(raw)
		instruction := "JSON sebelumnya tidak valid. Periksa kembali skema dan keluarkan hanya JSON valid."
		if err == nil && len(plan.Questions) > 0 && !input.AllowQuestions {
			err = fmt.Errorf("tidak boleh bertanya lagi")
			instruction = "Kamu tidak boleh bertanya lagi. Ambil asumsi yang masuk akal, tulis asumsi itu secara eksplisit di reply dan steps, dan kosongkan questions. Keluarkan hanya JSON valid."
		}
		if err == nil {
			plan.ResearchSummary = input.Research.Summary
			plan.ResearchUINotes = input.Research.UINotes
			plan.ResearchSources = input.Research.Sources
			return plan, retries, nil
		}
		lastErr = err
		retries++
		// resend dengan instruksi lebih ketat
		input.RetryInstruction = instruction
		inputJSON, err = json.Marshal(input)
		if err != nil {
			return aitypes.Plan{}, retries, err
		}
		userPrompt = string(inputJSON)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("gagal menyusun rencana")
	}
	return aitypes.Plan{}, retries, lastErr
}
