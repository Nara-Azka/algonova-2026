package ai

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// completeGenAI memanggil Gemini API lewat SDK google.golang.org/genai.
func completeGenAI(ctx context.Context, model, key, systemPrompt, userPrompt string, jsonMode bool) (string, error) {
	if key == "" {
		return "", fmt.Errorf("kunci API Gemini belum diisi")
	}
	if model == "" {
		return "", fmt.Errorf("model Gemini belum diisi")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", err
	}

	cfg := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPrompt}}},
	}
	if jsonMode {
		cfg.ResponseMIMEType = "application/json"
	}
	temp := float32(0.2)
	cfg.Temperature = &temp

	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(userPrompt), cfg)
	if err != nil {
		return "", err
	}
	if resp == nil {
		return "", fmt.Errorf("balasan kosong")
	}
	text := resp.Text()
	if strings.TrimSpace(text) == "" {
		if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
			for _, p := range resp.Candidates[0].Content.Parts {
				text += p.Text
			}
		}
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("balasan kosong")
	}
	return text, nil
}
