package ai

// Complexity menjelaskan apakah proyek terlalu rumit.
type Complexity struct {
	NeedsDatabase bool   `json:"needs_database"`
	NeedsBackend  bool   `json:"needs_backend"`
	NeedsAI       bool   `json:"needs_ai"`
	Reason        string `json:"reason"`
}

// Approach menjelaskan cara Coordinator menyiapkan permintaan sebelum coding.
type Approach string

const (
	ApproachDirect        Approach = "direct"
	ApproachResearch      Approach = "research"
	ApproachBrainstorming Approach = "brainstorming"
)

// Plan adalah rencana yang disusun Coordinator sebelum kode dibuat.
type Plan struct {
	Summary    string     `json:"summary"`
	Steps      []string   `json:"steps"`
	Complexity Complexity `json:"complexity"`
	Approach   Approach   `json:"approach"`
	Reason     string     `json:"reason"`
	Reply      string     `json:"reply"`
	// AdditionalFeatures adalah fitur yang belum pernah diminta atau disetujui pengguna.
	// Selama masih ada isinya, kode tidak dibuat dan pengguna dimintai persetujuan.
	AdditionalFeatures []string `json:"additional_features,omitempty"`
	// Questions diisi bila informasi penting masih kurang; pengguna ditanya, bukan diriset.
	Questions       []string         `json:"questions,omitempty"`
	ResearchSummary string           `json:"research_summary,omitempty"`
	ResearchUINotes string           `json:"research_ui_notes,omitempty"`
	ResearchSources []ResearchSource `json:"research_sources,omitempty"`
}

// TooComplex mengembalikan true bila proyek membutuhkan database, backend, atau AI di dalamnya.
func (p Plan) TooComplex() bool {
	return p.Complexity.NeedsDatabase || p.Complexity.NeedsBackend || p.Complexity.NeedsAI
}

// CoordinatorRequest adalah permintaan ke Coordinator.
type CoordinatorRequest struct {
	Prompt      string   `json:"prompt"`
	History     []string `json:"history,omitempty"`
	CurrentCode string   `json:"current_code,omitempty"`
}

// CoordinatorResponse adalah balasan Coordinator ke frontend.
type CoordinatorResponse struct {
	OK      bool   `json:"ok"`
	Plan    *Plan  `json:"plan,omitempty"`
	Reply   string `json:"reply,omitempty"`
	Error   string `json:"error,omitempty"`
	Retries int    `json:"retries,omitempty"`
}
