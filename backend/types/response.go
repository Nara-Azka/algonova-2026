package types

// ProjectResponse adalah balasan berisi satu proyek.
type ProjectResponse struct {
	Project Project `json:"project"`
}

// ProjectsResponse adalah balasan berisi daftar proyek.
type ProjectsResponse struct {
	Projects []Project `json:"projects"`
}

// ApplyResponse adalah balasan saat menerapkan draft.
type ApplyResponse struct {
	OK      bool    `json:"ok"`
	Error   string  `json:"error,omitempty"`
	Retry   bool    `json:"retry,omitempty"`
	Project Project `json:"project"`
}

// SaveResponse adalah balasan saat menyimpan proyek.
type SaveResponse struct {
	Saved bool `json:"saved"`
}

// ErrorResponse adalah balasan kesalahan umum.
type ErrorResponse struct {
	Error string `json:"error"`
}

// SessionResponse adalah balasan status session percobaan.
type SessionResponse struct {
	HasSession        bool `json:"hasSession"`
	NeedsVerification bool `json:"needsVerification"`
}
