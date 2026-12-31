package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-tool-builder/types"
)

const maxSummaryRunes = 2000

// historyNote ditambahkan ke prompt sistem bila input memuat chat_summary.
const historyNote = "\n\nCatatan konteks: field chat_summary adalah ringkasan inti percakapan sebelumnya (tujuan, keputusan yang disetujui, fitur yang sudah ada, hal yang ditolak). chat_history hanya berisi giliran terbaru. Anggap keduanya konteks yang sah. Jika bertentangan, giliran terbaru yang menang."

// SummaryInput berisi ringkasan lama dan satu giliran baru.
type SummaryInput struct {
	PreviousSummary string                   `json:"previous_summary"`
	EarlierTurns    []types.ConversationTurn `json:"earlier_turns,omitempty"`
	UserMessage     string                   `json:"user_message"`
	AIReply         string                   `json:"ai_reply"`
	Decision        string                   `json:"decision"`
}

// SummarizeChat menggabungkan ringkasan lama dengan giliran terbaru menjadi ringkasan inti baru.
func SummarizeChat(ctx context.Context, input SummaryInput) (string, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	raw, err := Complete(ctx, ChatSummaryPrompt(), string(inputJSON))
	if err != nil {
		return "", err
	}
	summary := strings.TrimSpace(unwrapJSONFence(raw))
	if summary == "" {
		return "", fmt.Errorf("ringkasan kosong")
	}
	if r := []rune(summary); len(r) > maxSummaryRunes {
		summary = string(r[:maxSummaryRunes])
	}
	return summary, nil
}
