package database

import (
	"encoding/json"
	"fmt"
	"net/url"

	"ai-tool-builder/types"
)

// createGeneratedCode menyimpan draft/final code dan mengembalikan generated_code_id.
func CreateGeneratedCode(accountID, projectID, code string, isDraft bool) (string, error) {
	body := map[string]any{
		"account_id": accountID,
		"project_id": projectID,
		"code":       code,
		"is_draft":   isDraft,
	}
	data, status, err := SupabaseRequest("POST", "/rest/v1/ai_generated_code", nil, body)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("gagal menyimpan kode proyek: %s", string(data))
	}
	var rows []struct {
		GeneratedCodeID string `json:"generated_code_id"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return "", err
	}
	if len(rows) == 0 || rows[0].GeneratedCodeID == "" {
		return "", fmt.Errorf("Supabase tidak mengembalikan generated_code_id")
	}
	return rows[0].GeneratedCodeID, nil
}

func ApplyGeneratedCode(accountID, generatedCodeID, code string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("generated_code_id", "eq."+generatedCodeID)
	q.Set("select", "generated_code_id")
	body := map[string]any{"code": code, "is_draft": false}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/ai_generated_code", q, body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal menerapkan kode di Supabase: %s", string(data))
	}
	var rows []struct {
		GeneratedCodeID string `json:"generated_code_id"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("draft kode tidak ditemukan di Supabase")
	}
	return nil
}

func DeleteGeneratedDraft(accountID, generatedCodeID string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("generated_code_id", "eq."+generatedCodeID)
	q.Set("is_draft", "eq.true")
	data, status, err := SupabaseRequest("DELETE", "/rest/v1/ai_generated_code", q, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal menghapus draft kode dari Supabase: %s", string(data))
	}
	return nil
}

// ListDrafts mengembalikan draf terbaru tiap proyek milik akun, dengan kunci project_id.
func ListDrafts(accountID string) (map[string]types.Draft, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("is_draft", "eq.true")
	q.Set("select", "generated_code_id,project_id,code")
	q.Set("order", "created_at.desc")
	data, status, err := SupabaseRequest("GET", "/rest/v1/ai_generated_code", q, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("gagal membaca draf dari Supabase: %s", string(data))
	}
	var rows []struct {
		GeneratedCodeID string `json:"generated_code_id"`
		ProjectID       string `json:"project_id"`
		Code            string `json:"code"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	drafts := map[string]types.Draft{}
	for _, row := range rows {
		if _, ada := drafts[row.ProjectID]; !ada {
			drafts[row.ProjectID] = types.Draft{HTML: row.Code, GeneratedCodeID: row.GeneratedCodeID}
		}
	}
	return drafts, nil
}
