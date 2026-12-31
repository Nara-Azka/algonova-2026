package types

// Settings adalah pengaturan akun yang tersimpan di tabel account_settings.
type Settings struct {
	Theme                string `json:"theme"`
	FontSize             string `json:"font_size"`
	UserCallName         string `json:"user_call_name"`
	CustomInstructions   string `json:"custom_instructions"`
	ResearchMode         string `json:"research_mode"`
	ExplainAfterCreation bool   `json:"explain_after_creation"`
}

// UsageItem adalah pemakaian satu jatah harian.
type UsageItem struct {
	Used  int `json:"used"`
	Limit int `json:"limit"`
}

// SettingsResponse adalah isi halaman Settings.
type SettingsResponse struct {
	ID       string               `json:"id"`
	Username string               `json:"username"`
	Email    string               `json:"email"`
	Usage    map[string]UsageItem `json:"usage"`
	Saved    bool                 `json:"saved"` // false bila akun belum pernah menyimpan pengaturan
	Settings Settings             `json:"settings"`
}
