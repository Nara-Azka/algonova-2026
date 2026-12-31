package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"ai-tool-builder/types"
)

// CreateProject membuat conversation kosong lalu baris project yang menunjuk ke sana.
// Kalau project gagal dibuat, conversation dihapus lagi. Mengembalikan conversation_id.
func CreateProject(accountID, projectID, projectName, title string) (string, error) {
	conversationID, err := createConversation(accountID, title)
	if err != nil {
		return "", err
	}
	err = WriteRow("POST", "project", "", "", map[string]any{
		"project_id":      projectID,
		"account_id":      accountID,
		"project_name":    projectName,
		"title":           title,
		"conversation_id": conversationID,
	})
	if err != nil {
		if undoErr := DeleteConversation(accountID, conversationID); undoErr != nil {
			fmt.Println("err (from SUPABASE project undo): ", undoErr)
		}
		return "", err
	}
	return conversationID, nil
}

// ListProjects mengambil semua project milik akun beserta conversation-nya, terbaru lebih dulu.
func ListProjects(accountID string) ([]types.ProjectRecord, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("select", "project_id,project_name,title,current_code_id,conversation(conversation_id,chat_context,chat)")
	q.Set("order", "created_at.desc")
	data, status, err := SupabaseRequest("GET", "/rest/v1/project", q, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("gagal mengambil daftar project: %s", string(data))
	}
	var rows []types.ProjectRecord
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// UpdateProject mengubah kolom project milik akun. Gagal bila project tidak ditemukan.
func UpdateProject(accountID, projectID string, fields map[string]any) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("project_id", "eq."+projectID)
	q.Set("select", "project_id")
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/project", q, fields)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal memperbarui project: %s", string(data))
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return err
	}
	if len(rows) == 0 {
		return errors.New("project tidak ditemukan di Supabase")
	}
	return nil
}

// DeleteProject menghapus conversation; project, kode, dan versinya ikut terhapus oleh database.
// Rencana dan riset tidak punya relasi ke project, jadi dihapus lewat ID yang tercatat di chat.
func DeleteProject(accountID, conversationID string, turns []types.ConversationTurn) error {
	if err := DeleteConversation(accountID, conversationID); err != nil {
		return err
	}
	var plans, researches []string
	for _, turn := range turns {
		if turn.AI == nil {
			continue
		}
		if id := turn.AI.PlanID; id != nil && *id != "" {
			plans = append(plans, *id)
		}
		if id := turn.AI.ResearchResultID; id != nil && *id != "" {
			researches = append(researches, *id)
		}
	}
	// Project sudah terhapus, jadi kegagalan membersihkan sisanya cukup dicatat.
	if err := errors.Join(
		deleteByIDs(accountID, "plan", "plan_id", plans),
		deleteByIDs(accountID, "ai_research_result", "research_result_id", researches),
	); err != nil {
		fmt.Println("err (from SUPABASE project cleanup): ", err)
	}
	return nil
}

// deleteByIDs menghapus baris milik akun per 50 ID supaya alamat permintaan tidak terlalu panjang.
func deleteByIDs(accountID, table, column string, ids []string) error {
	for len(ids) > 0 {
		n := min(len(ids), 50)
		q := url.Values{}
		q.Set("account_id", "eq."+accountID)
		q.Set(column, "in.("+strings.Join(ids[:n], ",")+")")
		data, status, err := SupabaseRequest("DELETE", "/rest/v1/"+table, q, nil)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return fmt.Errorf("gagal menghapus %s: %s", table, string(data))
		}
		ids = ids[n:]
	}
	return nil
}
