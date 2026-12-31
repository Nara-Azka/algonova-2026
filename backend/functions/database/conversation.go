package database

import (
	"encoding/json"
	"fmt"
	"net/url"

	"ai-tool-builder/types"
)

// createConversation membuat baris conversation kosong dan mengembalikan conversation_id.
func createConversation(accountID, chatContext string) (string, error) {
	body := map[string]any{
		"account_id":   accountID,
		"chat_context": chatContext,
		"chat":         []types.ConversationTurn{},
	}
	data, status, err := SupabaseRequest("POST", "/rest/v1/conversation", nil, body)
	if err != nil {
		fmt.Println("err: ", err)
		return "", err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal membuat conversation: %s", string(data))
		fmt.Println("err: ", err)
		return "", err
	}
	var rows []types.ConversationRecord
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		if err == nil {
			err = fmt.Errorf("balasan conversation kosong: %s", string(data))
		}
		fmt.Println("err: ", err)
		return "", err
	}
	return rows[0].ConversationID, nil
}

// updateConversationChat mengganti seluruh isi chat pada conversation.
func UpdateConversationChat(accountID, conversationID string, chat []types.ConversationTurn) error {
	if chat == nil {
		chat = []types.ConversationTurn{}
	}
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("conversation_id", "eq."+conversationID)
	body := map[string]any{"chat": chat}
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/conversation", q, body)
	if err != nil {
		fmt.Println("err: ", err)
		return err
	}
	if status < 200 || status >= 300 {
		err := fmt.Errorf("gagal memperbarui conversation: %s", string(data))
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

// getConversationChat mengambil riwayat chat milik akun dari tabel conversation.
func GetConversationChat(accountID, conversationID string) ([]types.ConversationTurn, error) {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("conversation_id", "eq."+conversationID)
	q.Set("select", "chat")
	q.Set("limit", "1")
	data, status, err := SupabaseRequest("GET", "/rest/v1/conversation", q, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("gagal mengambil riwayat conversation: %s", string(data))
	}
	var rows []struct {
		Chat []types.ConversationTurn `json:"chat"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("conversation tidak ditemukan")
	}
	return rows[0].Chat, nil
}

func DeleteConversation(accountID, conversationID string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("conversation_id", "eq."+conversationID)
	data, status, err := SupabaseRequest("DELETE", "/rest/v1/conversation", q, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal menghapus conversation: %s", string(data))
	}
	return nil
}

func UpdateConversationMetadata(accountID, conversationID string, fields map[string]string) error {
	q := url.Values{}
	q.Set("account_id", "eq."+accountID)
	q.Set("conversation_id", "eq."+conversationID)
	data, status, err := SupabaseRequest("PATCH", "/rest/v1/conversation", q, fields)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal memperbarui metadata conversation: %s", string(data))
	}
	return nil
}
