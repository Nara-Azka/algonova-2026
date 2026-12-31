package database

import (
	"encoding/json"
	"fmt"
)

// Batas pemakaian AI per akun per hari. Hari berganti pukul 00.00 WIB.
const (
	MaxChatPerDay     = 50
	MaxCodePerDay     = 10
	MaxResearchPerDay = 25
)

// TakeChatQuota memakai satu jatah chat harian. false berarti jatah hari ini habis.
func TakeChatQuota(accountID string) (bool, error) {
	return takeAIQuota(accountID, "chat", MaxChatPerDay)
}

// TakeCodeQuota memakai satu jatah pembuatan kode harian. false berarti jatah hari ini habis.
func TakeCodeQuota(accountID string) (bool, error) {
	return takeAIQuota(accountID, "code", MaxCodePerDay)
}

// TakeResearchQuota memakai satu jatah riset harian. false berarti jatah hari ini habis.
func TakeResearchQuota(accountID string) (bool, error) {
	return takeAIQuota(accountID, "research", MaxResearchPerDay)
}

// takeAIQuota memeriksa dan menambah hitungan dalam satu langkah di database,
// jadi permintaan serentak tidak bisa melewati batas.
func takeAIQuota(accountID, kind string, limit int) (bool, error) {
	body := map[string]any{"p_account": accountID, "p_kind": kind, "p_limit": limit}
	data, status, err := SupabaseRequest("POST", "/rest/v1/rpc/take_ai_quota", nil, body)
	if err != nil {
		return false, err
	}
	if status < 200 || status >= 300 {
		return false, fmt.Errorf("gagal memeriksa kuota %s: %s", kind, string(data))
	}
	var allowed *bool
	if err := json.Unmarshal(data, &allowed); err != nil {
		return false, fmt.Errorf("balasan kuota %s tidak valid: %w", kind, err)
	}
	if allowed == nil {
		return false, fmt.Errorf("balasan kuota %s kosong", kind)
	}
	return *allowed, nil
}
