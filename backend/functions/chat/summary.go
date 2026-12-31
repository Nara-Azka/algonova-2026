package chat

import (
	"context"
	"fmt"
	"time"

	"ai-tool-builder/functions/ai"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/project"
	"ai-tool-builder/types"
)

// summarizeAsync membuat ringkasan inti percakapan setelah satu giliran selesai.
// Dikerjakan di belakang layar supaya pengguna tidak menunggu. Kegagalan hanya dicatat:
// giliran berikutnya tetap jalan dengan ringkasan sebelumnya.
func summarizeAsync(st *types.Store, projectID, accountID, conversationID string, turnIndex int) {
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				fmt.Println("err (from SUMMARY panic): ", rec)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		st.Mu.Lock()
		p := project.FindProject(st, projectID, accountID)
		if p == nil || turnIndex >= len(p.ConversationTurns) || p.ConversationTurns[turnIndex].AI == nil {
			st.Mu.Unlock()
			return
		}
		turns := append([]types.ConversationTurn(nil), p.ConversationTurns[:turnIndex+1]...)
		st.Mu.Unlock()

		previous, earlier := slimHistory(turns[:turnIndex], time.Now())
		input := ai.SummaryInput{
			PreviousSummary: previous,
			UserMessage:     turns[turnIndex].User.Chat,
			AIReply:         truncRunes(turns[turnIndex].AI.Reply, 2000),
			Decision:        turns[turnIndex].AI.Decision,
		}
		if previous == "" {
			input.EarlierTurns = earlier
		}
		summary, err := ai.SummarizeChat(ctx, input)
		if err != nil {
			fmt.Println("err (from SUMMARY): ", err)
			return
		}

		st.Mu.Lock()
		p = project.FindProject(st, projectID, accountID)
		if p == nil || turnIndex >= len(p.ConversationTurns) || p.ConversationTurns[turnIndex].AI == nil {
			st.Mu.Unlock()
			return
		}
		p.ConversationTurns[turnIndex].AI.Summary = summary
		all := append([]types.ConversationTurn(nil), p.ConversationTurns...)
		st.Mu.Unlock()
		if err := database.UpdateConversationChat(accountID, conversationID, all); err != nil {
			fmt.Println("err (from SUPABASE summary save): ", err)
		}
	}()
}
