package database

import (
	"encoding/json"
	"fmt"
	"net/url"

	"ai-tool-builder/types"
)

// getBrainstormingContext mengambil proses brainstorming yang dimiliki akun.
func GetBrainstormingContext(accountID, brainstormingID string) (types.BrainstormingContext, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("brainstorming_id", "eq."+brainstormingID)
	q.Set("select", "brainstorming_id,brainstorming_conclusion,process")
	q.Set("limit", "1")
	data, status, err := SupabaseRequest("GET", "/rest/v1/brainstorming", q, nil)
	if err != nil {
		return types.BrainstormingContext{}, err
	}
	if status < 200 || status >= 300 {
		return types.BrainstormingContext{}, fmt.Errorf("gagal mengambil brainstorming: %s", string(data))
	}
	var rows []types.BrainstormingContext
	if err := json.Unmarshal(data, &rows); err != nil {
		return types.BrainstormingContext{}, err
	}
	if len(rows) == 0 {
		return types.BrainstormingContext{}, fmt.Errorf("brainstorming tidak ditemukan: %s", brainstormingID)
	}
	return rows[0], nil
}

// createPlan menyimpan rencana ke tabel plan dan mengembalikan plan_id.
func CreatePlan(accountID, planning string) (string, error) {
	body := map[string]any{
		"account_id": accountID,
		"planning":   planning,
	}
	data, status, err := SupabaseRequest("POST", "/rest/v1/plan", nil, body)
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal membuat plan: %s", string(data))
		fmt.Println("err: ", err)
		return "", err
	}
	var rows []types.PlanRecord
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		if err == nil {
			err = fmt.Errorf("balasan plan kosong: %s", string(data))
		}
		fmt.Println("err: ", err)
		return "", err
	}
	return rows[0].PlanID, nil
}

// createResearchResult menyimpan temuan Researcher sebagai JSON di Supabase.
func CreateResearchResult(accountID string, conclusion any) (string, error) {
	body := map[string]any{
		"account_id": accountID,
		"conclusion": conclusion,
	}
	data, status, err := SupabaseRequest("POST", "/rest/v1/ai_research_result", nil, body)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("gagal menyimpan hasil research: %s", string(data))
	}
	var rows []struct {
		ResearchResultID string `json:"research_result_id"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return "", err
	}
	if len(rows) == 0 || rows[0].ResearchResultID == "" {
		return "", fmt.Errorf("Supabase tidak mengembalikan research_result_id")
	}
	return rows[0].ResearchResultID, nil
}

// GetPlan mengambil isi rencana (JSON) milik akun. Dipakai saat pengguna menjawab persetujuan rencana.
func GetPlan(accountID, planID string) (string, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("plan_id", "eq."+planID)
	q.Set("select", "planning")
	q.Set("limit", "1")
	data, status, err := SupabaseRequest("GET", "/rest/v1/plan", q, nil)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("gagal mengambil plan: %s", string(data))
	}
	var rows []types.PlanRecord
	if err := json.Unmarshal(data, &rows); err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("plan tidak ditemukan: %s", planID)
	}
	return rows[0].Planning, nil
}
