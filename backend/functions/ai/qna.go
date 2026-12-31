package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

const (
	maxQuestions     = 4
	maxQuestionRunes = 300
	maxQnAAttempts   = 3
	defaultQnAIntro  = "Sebelum aku menyusun rencana dan membuat kode, aku perlu memastikan beberapa hal:"
	defaultClarify   = "Aku belum yakin maksud jawabanmu:"
	qnaClosingLine   = "Jawab dalam satu pesan, boleh singkat. Setelah itu aku lanjut menyusun rencana."
)

// QnAInput berisi konteks untuk Coordinator menyusun pertanyaan atau menilai jawaban pengguna.
type QnAInput struct {
	CurrentPrompt    string                       `json:"current_prompt"`
	ChatHistory      []types.ConversationTurn     `json:"chat_history"`
	ChatSummary      string                       `json:"chat_summary,omitempty"`
	Brainstormings   []types.BrainstormingContext `json:"brainstormings"`
	RetryInstruction string                       `json:"retry_instruction,omitempty"`
	// RequireBasics: karya baru, jadi tema, warna utama, dan mekanisme utama harus terkumpul dulu.
	RequireBasics bool `json:"require_basics"`
}

// QnAResult adalah pembuka dan pertanyaan yang akan ditampilkan ke pengguna.
type QnAResult struct {
	Reply     string   `json:"reply"`
	Questions []string `json:"questions"`
	Missing   bool     `json:"-"` // tema, warna utama, atau mekanisme belum ada
}

// AskQuestions meminta Coordinator mengajukan minimal 1 pertanyaan. Jawaban tanpa pertanyaan
// ditolak dan diulang, jadi tahap tanya jawab tidak bisa dilewati oleh model.
func AskQuestions(ctx context.Context, input QnAInput) (QnAResult, error) {
	var lastErr error
	for attempt := 0; attempt < maxQnAAttempts; attempt++ {
		inputJSON, err := json.Marshal(input)
		if err != nil {
			return QnAResult{}, err
		}
		raw, err := Complete(ctx, CoordinatorQnAPrompt(), string(inputJSON))
		if err != nil {
			return QnAResult{}, err
		}
		result, err := parseQnA(raw)
		if err == nil {
			return result, nil
		}
		lastErr = err
		input.RetryInstruction = "Jawaban sebelumnya ditolak: " + err.Error() + ". Wajib ada minimal 1 pertanyaan. Keluarkan hanya JSON valid sesuai skema."
	}
	return QnAResult{}, lastErr
}

// CheckAnswers menilai apakah jawaban pengguna sudah cukup. Bila belum, hasilnya berisi
// pertanyaan lanjutan untuk manusia. Kekurangan informasi tidak boleh diselesaikan dengan riset.
func CheckAnswers(ctx context.Context, input QnAInput) (bool, QnAResult, error) {
	var lastErr error
	for attempt := 0; attempt < maxQnAAttempts; attempt++ {
		inputJSON, err := json.Marshal(input)
		if err != nil {
			return false, QnAResult{}, err
		}
		raw, err := Complete(ctx, CoordinatorSufficiencyPrompt(), string(inputJSON))
		if err != nil {
			return false, QnAResult{}, err
		}
		enough, result, err := parseSufficiency(raw)
		if err == nil {
			if input.RequireBasics {
				enough, result = requireBasics(raw, input.CurrentPrompt, enough, result)
			}
			return enough, result, nil
		}
		lastErr = err
		input.RetryInstruction = "Jawaban sebelumnya ditolak: " + err.Error() + ". Bila enough false, wajib isi minimal 1 pertanyaan. Keluarkan hanya JSON valid sesuai skema."
	}
	return false, QnAResult{}, lastErr
}

// requireBasics memastikan tiga hal dasar sudah terkumpul, apa pun penilaian model.
func requireBasics(raw, prompt string, enough bool, result QnAResult) (bool, QnAResult) {
	var basics struct {
		Theme     string `json:"theme"`
		MainColor string `json:"main_color"`
		Mechanism string `json:"mechanism"`
	}
	_ = json.Unmarshal([]byte(unwrapJSONFence(raw)), &basics) // JSON sudah diperiksa parseSufficiency
	var missing []string
	for _, f := range [][2]string{
		{basics.Theme, "Temanya apa?"},
		{basics.MainColor, "Warna utamanya apa?"},
		{basics.Mechanism, "Mekanisme utamanya bagaimana (apa yang bisa dilakukan pengguna)?"},
	} {
		if strings.TrimSpace(f[0]) == "" {
			missing = append(missing, f[1])
		}
	}
	if len(missing) > 0 {
		if enough || len(result.Questions) == 0 {
			result = QnAResult{Questions: missing}
		}
		result.Missing = true
		return false, result
	}
	if strings.Contains(strings.ToLower(prompt), "buat sekarang") {
		return true, QnAResult{}
	}
	return enough, result
}

// IsPlainYes: balasan yang isinya hanya kata setuju, tanpa syarat atau tambahan.
func IsPlainYes(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return strings.ContainsRune(" \t\n.,!", r)
	})
	for _, w := range words {
		switch w {
		case "iya", "ya", "y", "ok", "oke", "setuju", "se7", "lanjut", "gas":
		default:
			return false
		}
	}
	return len(words) > 0
}

func unwrapJSONFence(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	return strings.TrimSpace(raw)
}

// extractQuestions menerima array string atau objek {"question": "..."} dan merapikannya.
func extractQuestions(items []any) []string {
	var questions []string
	for _, item := range items {
		switch v := item.(type) {
		case string:
			questions = append(questions, v)
		case map[string]any:
			for _, key := range []string{"question", "text", "pertanyaan"} {
				if s, ok := v[key].(string); ok {
					questions = append(questions, s)
					break
				}
			}
		}
	}
	questions = cleanList(questions)
	if len(questions) > maxQuestions {
		questions = questions[:maxQuestions]
	}
	for i, q := range questions {
		if r := []rune(q); len(r) > maxQuestionRunes {
			questions[i] = string(r[:maxQuestionRunes])
		}
	}
	return questions
}

// parseQnA memvalidasi JSON pertanyaan dari model. Minimal 1 pertanyaan.
func parseQnA(raw string) (QnAResult, error) {
	var schema struct {
		Reply     string `json:"reply"`
		Questions []any  `json:"questions"`
	}
	if err := json.Unmarshal([]byte(unwrapJSONFence(raw)), &schema); err != nil {
		return QnAResult{}, fmt.Errorf("JSON pertanyaan tidak valid: %w", err)
	}
	questions := extractQuestions(schema.Questions)
	if len(questions) == 0 {
		return QnAResult{}, fmt.Errorf("tidak ada pertanyaan")
	}
	return QnAResult{Reply: strings.TrimSpace(schema.Reply), Questions: questions}, nil
}

// parseSufficiency memvalidasi penilaian kecukupan jawaban.
func parseSufficiency(raw string) (bool, QnAResult, error) {
	var schema struct {
		Enough    bool   `json:"enough"`
		Reply     string `json:"reply"`
		Questions []any  `json:"questions"`
	}
	if err := json.Unmarshal([]byte(unwrapJSONFence(raw)), &schema); err != nil {
		return false, QnAResult{}, fmt.Errorf("JSON penilaian tidak valid: %w", err)
	}
	if schema.Enough {
		return true, QnAResult{}, nil
	}
	questions := extractQuestions(schema.Questions)
	if len(questions) == 0 {
		return false, QnAResult{}, fmt.Errorf("enough false tetapi tidak ada pertanyaan")
	}
	return false, QnAResult{Reply: strings.TrimSpace(schema.Reply), Questions: questions}, nil
}

// cleanList membuang item kosong dan duplikat, serta merapikan spasi.
func cleanList(items []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		key := strings.ToLower(item)
		if item == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

func numbered(items []string) string {
	var b strings.Builder
	for i, item := range items {
		fmt.Fprintf(&b, "%d. %s\n", i+1, item)
	}
	return b.String()
}

// FormatQuestions menyusun teks balasan yang berisi pertanyaan bernomor.
func FormatQuestions(result QnAResult) string {
	intro := result.Reply
	if intro == "" {
		intro = defaultQnAIntro
	}
	return intro + "\n\n" + numbered(result.Questions) + "\n" + qnaClosingLine
}

// FormatClarification dipakai saat jawaban pengguna atas rencana belum jelas.
func FormatClarification(reply string, questions []string) string {
	reply = strings.TrimSpace(reply)
	if reply == "" {
		reply = defaultClarify
	}
	return reply + "\n\n" + numbered(questions) + "\nKode belum dibuat. Jawab singkat saja, lalu aku lanjutkan."
}

// FormatPlanApproval menyusun rencana yang harus disetujui pengguna sebelum kode dibuat.
func FormatPlanApproval(plan aitypes.Plan) string {
	var b strings.Builder
	if reply := strings.TrimSpace(plan.Reply); reply != "" {
		b.WriteString(reply + "\n\n")
	}
	b.WriteString("Rencana: " + plan.Summary + "\n\nLangkah:\n" + numbered(plan.Steps))
	if len(plan.AdditionalFeatures) > 0 {
		b.WriteString("\nFitur tambahan yang belum pernah kamu minta (TIDAK dikerjakan kecuali kamu setujui):\n" + numbered(plan.AdditionalFeatures))
	}
	b.WriteString("\nKode belum dibuat. Balas \"setuju\" untuk mulai, atau tulis perubahan yang kamu mau.")
	if len(plan.AdditionalFeatures) > 0 {
		b.WriteString(" Sebutkan juga fitur tambahan mana yang disetujui.")
	}
	return b.String()
}
