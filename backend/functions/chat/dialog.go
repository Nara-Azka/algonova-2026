package chat

import (
	"strings"

	"ai-tool-builder/types"
)

// phase menunjukkan di tahap mana percakapan berada saat pesan baru masuk.
type phase int

const (
	// phaseFresh: permintaan baru. Coordinator wajib bertanya dulu.
	phaseFresh phase = iota
	// phaseAnsweringQnA: pengguna sedang menjawab pertanyaan Coordinator.
	phaseAnsweringQnA
	// phaseAnsweringPlanApproval: pengguna sedang menjawab rencana yang menunggu persetujuan.
	phaseAnsweringPlanApproval
)

// maxQnARounds membatasi berapa kali berturut-turut Coordinator boleh bertanya lagi,
// supaya pengguna tidak terjebak. Setelah batas ini, Coordinator mengambil asumsi
// yang ditulis di rencana, dan pengguna tetap menyetujui rencana itu sebelum kode dibuat.
const maxQnARounds = 3

type dialogState struct {
	Phase      phase
	QnARounds  int      // giliran "qna" berturut-turut sebelum pesan ini
	Pending    []string // fitur tambahan yang sedang ditanyakan
	PlanID     *string  // rencana yang menunggu persetujuan
	ResearchID *string  // riset milik rencana itu
	PlanShown  bool     // balasan terakhir adalah rencana, bukan pertanyaan klarifikasi
}

// readDialogState membaca tahap percakapan dari riwayat. Turn terakhir yang belum dijawab AI
// adalah pesan yang sedang diproses, jadi dilewati. Giliran berstatus "chat" (pesan galat)
// diabaikan agar galat tidak mengulang tahap tanya jawab.
func readDialogState(history []types.ConversationTurn) dialogState {
	end := len(history)
	if end > 0 && history[end-1].AI == nil {
		end--
	}
	for i := end - 1; i >= 0; i-- {
		ai := history[i].AI
		if ai == nil || ai.Decision == "chat" {
			continue
		}
		switch ai.Decision {
		case "qna":
			state := dialogState{Phase: phaseAnsweringQnA}
			for j := i; j >= 0; j-- {
				a := history[j].AI
				if a == nil || a.Decision == "chat" {
					continue
				}
				if a.Decision != "qna" {
					break
				}
				state.QnARounds++
			}
			return state
		// "research" dan "brainstorming": riwayat lama, rencananya juga menunggu persetujuan.
		case "plan_approval", "research", "brainstorming":
			if ai.Decision != "plan_approval" && ai.PlanID == nil {
				return dialogState{}
			}
			return dialogState{
				PlanShown:  ai.Decision != "plan_approval" || strings.Contains(ai.Reply, `Balas "setuju"`),
				Phase:      phaseAnsweringPlanApproval,
				Pending:    ai.PendingFeatures,
				PlanID:     ai.PlanID,
				ResearchID: ai.ResearchResultID,
			}
		default:
			return dialogState{}
		}
	}
	return dialogState{}
}
