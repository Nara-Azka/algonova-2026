package database

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"ai-tool-builder/types"
)

const settingsFields = "theme,font_size,user_call_name,custom_instructions,research_mode,explain_after_creation"

// DefaultSettings sama dengan nilai bawaan kolom di tabel account_settings.
func DefaultSettings() types.Settings {
	return types.Settings{Theme: "system", FontSize: "normal", ResearchMode: "concise", ExplainAfterCreation: true}
}

// GetSettings mengambil pengaturan akun. saved false berarti belum pernah disimpan.
func GetSettings(accountID string) (settings types.Settings, saved bool, err error) {
	var rows []types.Settings
	if err := SelectOne("account_settings", "account", accountID, settingsFields, &rows); err != nil {
		return DefaultSettings(), false, err
	}
	if len(rows) == 0 {
		return DefaultSettings(), false, nil
	}
	return rows[0], true, nil
}

// SaveSettings menyimpan kolom yang diberikan; barisnya dibuat bila belum ada.
func SaveSettings(accountID string, fields map[string]any) error {
	fields["updated_at"] = time.Now().UTC().Format(time.RFC3339Nano)
	q := url.Values{}
	q.Set("account", "eq."+accountID)
	q.Set("select", "account")
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/account_settings", q, fields)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal menyimpan pengaturan: %s", string(data))
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return err
	}
	if len(rows) > 0 {
		return nil
	}
	fields["account"] = accountID
	return WriteRow("POST", "account_settings", "", "", fields)
}

// GetUsage mengambil pemakaian AI hari ini (WIB) untuk ditampilkan.
func GetUsage(accountID string) (map[string]types.UsageItem, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("usage_date", "eq."+time.Now().In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02"))
	q.Set("select", "chat_count,code_count,research_count")
	data, status, err := SupabaseRequest("GET", "/rest/v1/ai_usage_daily", q, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("gagal mengambil pemakaian: %s", string(data))
	}
	var rows []struct {
		Chat     int `json:"chat_count"`
		Code     int `json:"code_count"`
		Research int `json:"research_count"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		rows = append(rows, struct {
			Chat     int `json:"chat_count"`
			Code     int `json:"code_count"`
			Research int `json:"research_count"`
		}{})
	}
	return map[string]types.UsageItem{
		"chat":     {Used: rows[0].Chat, Limit: MaxChatPerDay},
		"code":     {Used: rows[0].Code, Limit: MaxCodePerDay},
		"research": {Used: rows[0].Research, Limit: MaxResearchPerDay},
	}, nil
}

// DeleteAccount menghapus akun beserta semua datanya. Tabel lain ikut terhapus lewat relasi;
// baris password dihapus terakhir karena account yang menunjuk ke sana.
func DeleteAccount(accountID, passwordID string) error {
	if err := WriteRow("DELETE", "account", "account_id", accountID, nil); err != nil {
		return err
	}
	if err := WriteRow("DELETE", "password", "password_id", passwordID, nil); err != nil {
		fmt.Println("err (from SUPABASE password cleanup): ", err)
	}
	return nil
}
