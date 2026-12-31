package types

import (
	"sync"

	"ai-tool-builder/types/ai"
)

// Chat adalah satu chat di riwayat percakapan. R = "u" (pengguna), "a" (AI), atau "c" (catatan).
type Chat struct {
	R string `json:"r"`
	T string `json:"t"`
}

// Draft adalah kode hasil AI yang menunggu tombol "Simpan ke Project".
type Draft struct {
	HTML            string `json:"html"`
	Prompt          string `json:"prompt"`
	GeneratedCodeID string `json:"generated_code_id,omitempty"`
	Fail            bool   `json:"fail,omitempty"`
	Tried           bool   `json:"tried,omitempty"`
}

// Version adalah satu catatan versi yang sudah diterapkan.
type Version struct {
	N    int    `json:"n"`
	Time string `json:"time"`
	Sum  string `json:"sum"`
}

// Project adalah satu proyek beserta data yang disimpan.
type Project struct {
	ID                string             `json:"id"`
	AccountID         string             `json:"-"` // pemilik proyek
	Name              string             `json:"name"`
	ProjectName       string             `json:"projectName,omitempty"`
	Ct                string             `json:"ct,omitempty"`
	Rt                string             `json:"rt,omitempty"`
	Msgs              []Chat             `json:"msgs"`
	Draft             *Draft             `json:"draft"`
	Code              *string            `json:"code"`
	CodeID            string             `json:"-"` // kode yang sedang dipakai (project.current_code_id)
	HasResult         bool               `json:"hasResult"`
	Ver               []Version          `json:"ver"`
	Log               []string           `json:"log"`
	Fresh             bool               `json:"fresh"`
	Key               int                `json:"key"`
	Plan              *ai.Plan           `json:"plan,omitempty"`
	PlanApproved      bool               `json:"planApproved,omitempty"`
	Process           string             `json:"process,omitempty"`
	ConversationID    string             `json:"conversation_id,omitempty"`
	ConversationTurns []ConversationTurn `json:"conversation_turns,omitempty"`
}

// Store adalah data di memori yang dipakai server. Path adalah lokasi file JSON.
type Store struct {
	Mu       sync.Mutex
	Path     string
	Projects []Project
}
