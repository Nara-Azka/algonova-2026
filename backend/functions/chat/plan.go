package chat

import (
	"encoding/json"
	"errors"

	"ai-tool-builder/functions/database"
	aitypes "ai-tool-builder/types/ai"
)

// loadPlan membaca rencana yang menunggu persetujuan dari database.
func loadPlan(accountID string, planID *string) (aitypes.Plan, error) {
	if planID == nil || *planID == "" {
		return aitypes.Plan{}, errors.New("rencana yang menunggu persetujuan tidak ditemukan")
	}
	raw, err := database.GetPlan(accountID, *planID)
	if err != nil {
		return aitypes.Plan{}, err
	}
	var plan aitypes.Plan
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return aitypes.Plan{}, err
	}
	return plan, nil
}

// applyApprovedFeatures menambahkan fitur tambahan yang disetujui pengguna ke langkah kerja.
// Fitur yang tidak disetujui tidak pernah masuk ke rencana.
func applyApprovedFeatures(plan aitypes.Plan, approved []string) aitypes.Plan {
	out := plan
	out.Steps = append([]string(nil), plan.Steps...)
	for _, f := range approved {
		out.Steps = append(out.Steps, "Fitur tambahan yang disetujui pengguna: "+f)
	}
	out.AdditionalFeatures = nil
	return out
}
