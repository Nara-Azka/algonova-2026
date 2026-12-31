package chat

import (
	"time"

	"ai-tool-builder/types"
)

const (
	historyWindow   = 7 * 24 * time.Hour // riwayat mentah yang dikirim ke AI
	historyMaxTurns = 6                  // batas giliran mentah, tidak termasuk pesan sekarang
	replyMaxRunes   = 1200               // balasan AI yang panjang dipotong
)

func truncRunes(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "..."
	}
	return s
}

// slimHistory menyiapkan riwayat untuk dikirim ke model: ringkasan terbaru, ditambah giliran
// mentah dalam 7 hari terakhir (maksimal 6), ditambah pesan yang sedang diproses.
// ID dibuang dan balasan panjang dipotong. Ringkasan tidak ikut kedaluwarsa walau giliran
// mentahnya sudah lewat 7 hari. Giliran lama tanpa cap waktu tidak dibuang oleh jendela
// waktu, hanya oleh batas jumlah, agar percakapan lama tidak kehilangan konteks.
func slimHistory(turns []types.ConversationTurn, now time.Time) (string, []types.ConversationTurn) {
	done := turns
	var current *types.ConversationTurn
	if n := len(turns); n > 0 && turns[n-1].AI == nil {
		done = turns[:n-1]
		c := turns[n-1]
		current = &c
	}

	summary := ""
	for i := len(done) - 1; i >= 0; i-- {
		if done[i].AI != nil && done[i].AI.Summary != "" {
			summary = done[i].AI.Summary
			break
		}
	}

	var kept []types.ConversationTurn
	for i := len(done) - 1; i >= 0 && len(kept) < historyMaxTurns; i-- {
		t := done[i]
		if t.At != "" {
			if at, err := time.Parse(time.RFC3339, t.At); err == nil && now.Sub(at) > historyWindow {
				break
			}
		}
		slim := types.ConversationTurn{User: t.User}
		if t.AI != nil {
			slim.AI = &types.ConversationAI{
				Reply:           truncRunes(t.AI.Reply, replyMaxRunes),
				Decision:        t.AI.Decision,
				PendingFeatures: t.AI.PendingFeatures,
			}
		}
		kept = append(kept, slim)
	}
	out := make([]types.ConversationTurn, 0, len(kept)+1)
	for i := len(kept) - 1; i >= 0; i-- {
		out = append(out, kept[i])
	}
	if current != nil {
		out = append(out, types.ConversationTurn{User: current.User})
	}
	return summary, out
}
