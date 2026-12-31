package types

import "encoding/json"

// ConversationUser adalah sisi pengguna dalam satu putaran percakapan.
type ConversationUser struct {
	Chat string `json:"chat"`
}

// ConversationAI adalah sisi AI dalam satu putaran percakapan. Boleh null sampai AI menjawab.
type ConversationAI struct {
	Reply                string  `json:"reply"`
	Decision             string  `json:"decision"`
	PlanID               *string `json:"plan_id"`
	ResearchResultID     *string `json:"research_result_id,omitempty"`
	GenerateCodeResultID *string `json:"generate_code_result_id"`
	GenerateResultID     *string `json:"generate_result_id"`
	BrainstormingID      *string `json:"brainstorming_id"`
	ResultID             *string `json:"result_id"`
	// PendingFeatures diisi saat Decision == "plan_approval": fitur tambahan yang menunggu jawaban.
	PendingFeatures []string `json:"pending_features,omitempty"`
	// Summary adalah ringkasan inti percakapan sampai giliran ini (dibuat setelah balasan terkirim).
	Summary string `json:"summary,omitempty"`
}

// VersionRecord adalah satu baris ai_result: versi kode yang pernah diterapkan.
type VersionRecord struct {
	Version   string
	CodeID    string
	CreatedAt string
	ProjectID string
}

// ConversationTurn adalah satu putaran percakapan (pengguna + balasan AI).
type ConversationTurn struct {
	// At adalah waktu pesan pengguna masuk (RFC 3339). Dipakai untuk jendela riwayat 7 hari.
	At   string           `json:"at,omitempty"`
	User ConversationUser `json:"user"`
	AI   *ConversationAI  `json:"ai"`
}

// ConversationRecord adalah satu baris tabel conversation di Supabase.
type ConversationRecord struct {
	ConversationID string             `json:"conversation_id"`
	AccountID      string             `json:"account_id"`
	ChatContext    string             `json:"chat_context"`
	Chat           []ConversationTurn `json:"chat"`
	CreatedAt      string             `json:"created_at"`
}

// ProjectRecord adalah satu baris tabel project beserta conversation-nya.
type ProjectRecord struct {
	ProjectID     string             `json:"project_id"`
	ProjectName   string             `json:"project_name"`
	Title         string             `json:"title"`
	CurrentCodeID *string            `json:"current_code_id"` // null sampai ada kode yang diterapkan
	Conversation  ConversationRecord `json:"conversation"`
}

// PlanRecord adalah satu baris tabel plan di Supabase.
type PlanRecord struct {
	PlanID    string `json:"plan_id"`
	AccountID string `json:"account_id"`
	Planning  string `json:"planning"`
	CreatedAt string `json:"created_at"`
}

// BrainstormingContext adalah proses brainstorming yang dirujuk oleh satu turn chat.
type BrainstormingContext struct {
	BrainstormingID string          `json:"brainstorming_id"`
	Conclusion      string          `json:"brainstorming_conclusion"`
	Process         json.RawMessage `json:"process"`
}
