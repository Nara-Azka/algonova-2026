package database

import (
	"encoding/json"
	"fmt"
	"net/url"

	"ai-tool-builder/types"
)

// CreateVersion mencatat satu versi kode yang diterapkan ke tabel ai_result.
// Kodenya sendiri tetap utuh di ai_generated_code; tabel ini hanya menyimpan nomor versi.
func CreateVersion(accountID, version, codeID string) error {
	body := map[string]any{"account_id": accountID, "version": version, "code_id": codeID}
	data, status, err := SupabaseRequest("POST", "/rest/v1/ai_result", nil, body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal menyimpan versi: %s", string(data))
	}
	return nil
}

// ListVersions membaca versi kode milik akun, berurutan dari yang tertua.
// Kosongkan projectID untuk mengambil versi semua proyek akun itu.
func ListVersions(accountID, projectID string) ([]types.VersionRecord, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("select", "version,code_id,created_at,ai_generated_code!inner(project_id)")
	if projectID != "" {
		q.Set("ai_generated_code.project_id", "eq."+projectID)
	}
	q.Set("order", "created_at.asc")
	data, status, err := SupabaseRequest("GET", "/rest/v1/ai_result", q, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("gagal mengambil versi: %s", string(data))
	}
	var rows []struct {
		Version   string `json:"version"`
		CodeID    string `json:"code_id"`
		CreatedAt string `json:"created_at"`
		Code      struct {
			ProjectID string `json:"project_id"`
		} `json:"ai_generated_code"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	out := make([]types.VersionRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, types.VersionRecord{Version: row.Version, CodeID: row.CodeID, CreatedAt: row.CreatedAt, ProjectID: row.Code.ProjectID})
	}
	return out, nil
}

// GetCodeByID mengambil kode satu baris ai_generated_code milik akun.
func GetCodeByID(accountID, codeID string) (string, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("generated_code_id", "eq."+codeID)
	q.Set("select", "code")
	q.Set("limit", "1")
	data, status, err := SupabaseRequest("GET", "/rest/v1/ai_generated_code", q, nil)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("gagal mengambil kode versi: %s", string(data))
	}
	var rows []struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("kode versi tidak ditemukan")
	}
	return rows[0].Code, nil
}
