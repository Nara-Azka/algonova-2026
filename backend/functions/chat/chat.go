package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"ai-tool-builder/functions/ai"
	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/project"
	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

// GetProjectProcess memberi frontend tahap AI yang sedang berjalan.
func GetProjectProcess(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := project.ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := project.FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]string{"process": p.Process})
}

func setProjectProcess(st *types.Store, id, accountID, process string) error {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := project.FindProject(st, id, accountID)
	if p == nil {
		return fmt.Errorf("proyek tidak ditemukan")
	}
	p.Process = process
	return nil
}

// outcome adalah hasil akhir satu putaran chat yang ditulis ke riwayat dan dikirim ke browser.
type outcome struct {
	Reply      string
	Decision   string // qna, plan_approval, draft_ready, chat, atau nama approach
	ResearchID *string
	PlanID     *string
	Pending    []string // fitur tambahan yang menunggu jawaban pengguna
	Plan       *aitypes.Plan
	Log        string
}

// SendChat menjalankan Coordinator, Researcher, lalu Coordinator lagi untuk menyusun rencana.
func SendChat(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := project.ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	text, msg := common.ValidateChat(req.Text)
	if msg != "" {
		common.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	accountID := r.Header.Get("X-Account-ID")
	if accountID == "" {
		common.WriteError(w, http.StatusUnauthorized, "Akun tidak ditemukan.")
		return
	}

	st.Mu.Lock()
	p := project.FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Fresh || p.ConversationID == "" {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusConflict, "Isi Project title dan project-name sebelum chat dimulai.")
		return
	}
	if p.Process != "" {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusConflict, "AI masih memproses permintaan sebelumnya.")
		return
	}
	// Jatah harian dipakai sebelum AI dipanggil. Kalau kuota tidak bisa diperiksa, chat ditolak.
	if allowed, err := database.TakeChatQuota(accountID); err != nil || !allowed {
		st.Mu.Unlock()
		if err != nil {
			fmt.Println("err (from SUPABASE chat quota): ", err)
			common.WriteError(w, http.StatusServiceUnavailable, "Gagal memeriksa batas chat harian. Coba lagi.")
			return
		}
		common.WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Batas %d chat per hari sudah habis. Coba lagi setelah pukul 00.00 WIB.", database.MaxChatPerDay))
		return
	}
	p.Msgs = append(p.Msgs, types.Chat{R: "u", T: text})
	project.AddLog(p, "Permintaan dikirim ke AI")
	if p.ConversationTurns == nil {
		p.ConversationTurns = []types.ConversationTurn{}
	}
	p.ConversationTurns = append(p.ConversationTurns, types.ConversationTurn{
		At:   time.Now().UTC().Format(time.RFC3339),
		User: types.ConversationUser{Chat: text},
		AI:   nil,
	})
	if err := database.UpdateConversationChat(accountID, p.ConversationID, p.ConversationTurns); err != nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui riwayat conversation.")
		return
	}
	p.Process = "coordinator"
	conversationID := p.ConversationID
	projectTitle := p.Ct
	if projectTitle == "" {
		projectTitle = p.Name
	}
	projectName := p.ProjectName
	var currentCode *string
	// Draf yang belum disimpan adalah titik lanjut revisi berikutnya.
	source := p.Code
	if p.Draft != nil {
		source = &p.Draft.HTML
	}
	if source != nil {
		codeSnapshot := *source
		currentCode = &codeSnapshot
	}
	st.Mu.Unlock()

	// Pengaturan akun ikut dibaca AI. Kalau gagal diambil, chat tetap jalan dengan nilai bawaan.
	settings, _, settingsErr := database.GetSettings(accountID)
	if settingsErr != nil {
		fmt.Println("err (from SUPABASE settings): ", settingsErr)
	}
	ctx := ai.WithPreferences(r.Context(), settings)

	processFinished := false
	defer func() {
		if processFinished {
			return
		}
		st.Mu.Lock()
		if current := project.FindProject(st, id, r.Header.Get("X-Account-ID")); current != nil {
			current.Process = ""
		}
		st.Mu.Unlock()
	}()

	finish := func(o outcome) {
		st.Mu.Lock()
		current := project.FindProject(st, id, r.Header.Get("X-Account-ID"))
		if current == nil {
			st.Mu.Unlock()
			processFinished = true
			common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
			return
		}
		current.Process = ""
		current.Msgs = append(current.Msgs, types.Chat{R: "a", T: o.Reply})
		if len(current.ConversationTurns) > 0 {
			last := len(current.ConversationTurns) - 1
			current.ConversationTurns[last].AI = &types.ConversationAI{
				Reply:            o.Reply,
				Decision:         o.Decision,
				PlanID:           o.PlanID,
				ResearchResultID: o.ResearchID,
				PendingFeatures:  o.Pending,
			}
		}
		if o.Plan != nil {
			shown := *o.Plan
			current.Plan = &shown
		}
		project.AddLog(current, o.Log)
		turns := append([]types.ConversationTurn(nil), current.ConversationTurns...)
		snapshot := *current
		st.Mu.Unlock()
		processFinished = true
		if err := database.UpdateConversationChat(accountID, conversationID, turns); err != nil {
			fmt.Println("err (from SUPABASE conversation update): ", err)
		}
		common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: snapshot})
		if o.Decision != "chat" {
			summarizeAsync(st, id, accountID, conversationID, len(turns)-1)
		}
	}
	finishWithChatError := func(reply string, researchResultID *string) {
		finish(outcome{Reply: reply, Decision: "chat", ResearchID: researchResultID, Log: reply})
	}

	chatHistory, historyErr := database.GetConversationChat(accountID, conversationID)
	if historyErr != nil {
		fmt.Println("err (from SUPABASE conversation history): ", historyErr)
		finishWithChatError("Gagal mengambil riwayat chat untuk research. Coba lagi.", nil)
		return
	}
	brainstormings := []types.BrainstormingContext{}
	seenBrainstormings := map[string]bool{}
	for _, turn := range chatHistory {
		if turn.AI == nil || turn.AI.BrainstormingID == nil || *turn.AI.BrainstormingID == "" {
			continue
		}
		brainstormingID := *turn.AI.BrainstormingID
		if seenBrainstormings[brainstormingID] {
			continue
		}
		context, contextErr := database.GetBrainstormingContext(accountID, brainstormingID)
		if contextErr != nil {
			fmt.Println("err (from SUPABASE brainstorming history): ", contextErr)
			finishWithChatError("Gagal mengambil konteks brainstorming untuk research. Coba lagi.", nil)
			return
		}
		seenBrainstormings[brainstormingID] = true
		brainstormings = append(brainstormings, context)
	}
	// Ke model hanya dikirim ringkasan dan giliran terbaru; tahap dialog tetap dibaca dari riwayat penuh.
	chatSummary, modelHistory := slimHistory(chatHistory, time.Now())
	dialog := readDialogState(chatHistory)
	var (
		plan       aitypes.Plan
		planID     *string
		researchID *string
		err        error
	)
	qnaInput := ai.QnAInput{RequireBasics: currentCode == nil, CurrentPrompt: text, ChatHistory: modelHistory, ChatSummary: chatSummary, Brainstormings: brainstormings}

	// Aturan 1: permintaan baru wajib tanya jawab dulu, tanpa riset dan tanpa kode.
	if dialog.Phase == phaseFresh {
		qna, qnaErr := ai.AskQuestions(ctx, qnaInput)
		if qnaErr != nil {
			if ctx.Err() != nil {
				return
			}
			fmt.Println("err (from COORDINATOR qna): ", qnaErr)
			finishWithChatError(ai.BusyMessage(qnaErr, "Coordinator", "AI Coordinator gagal menyiapkan pertanyaan. Coba lagi."), nil)
			return
		}
		finish(outcome{Reply: ai.FormatQuestions(qna), Decision: "qna", Log: "Coordinator mengajukan pertanyaan sebelum riset dan pembuatan kode"})
		return
	}

	// Aturan 2: kode hanya dibuat setelah pengguna menyetujui rencana. Jawaban yang belum jelas
	// ditanyakan lagi, bukan ditebak.
	needPlanning := true
	if dialog.Phase == phaseAnsweringPlanApproval {
		pending, loadErr := loadPlan(accountID, dialog.PlanID)
		if loadErr != nil {
			fmt.Println("err (from SUPABASE plan load): ", loadErr)
			finishWithChatError("Gagal membaca rencana yang menunggu persetujuan. Kirim ulang permintaanmu.", dialog.ResearchID)
			return
		}
		judged, judgeErr := ai.ApprovalResult{Decision: ai.DecisionApprove}, error(nil)
		if !dialog.PlanShown || !ai.IsPlainYes(text) {
			judged, judgeErr = ai.JudgeApproval(ctx, ai.ApprovalInput{
				CurrentPrompt:   text,
				ChatHistory:     modelHistory,
				ChatSummary:     chatSummary,
				Plan:            pending,
				PendingFeatures: dialog.Pending,
			})
		}
		if judgeErr != nil {
			if ctx.Err() != nil {
				return
			}
			fmt.Println("err (from COORDINATOR approval): ", judgeErr)
			finishWithChatError(ai.BusyMessage(judgeErr, "Coordinator", "AI Coordinator gagal membaca jawabanmu atas rencana. Coba lagi."), dialog.ResearchID)
			return
		}
		switch judged.Decision {
		case ai.DecisionApprove:
			plan = applyApprovedFeatures(pending, judged.ApprovedFeatures)
			plan.Approach = aitypes.ApproachDirect // sudah disetujui, apa pun jenis rencananya
			planID, researchID = dialog.PlanID, dialog.ResearchID
			needPlanning = false
		case ai.DecisionClarify:
			finish(outcome{
				Reply:      ai.FormatClarification(judged.Reply, judged.Questions),
				Decision:   "plan_approval",
				ResearchID: dialog.ResearchID,
				PlanID:     dialog.PlanID,
				Pending:    dialog.Pending,
				Plan:       &pending,
				Log:        "Coordinator meminta kejelasan atas jawaban persetujuan rencana",
			})
			return
		}
	}

	// Menyusun rencana. Semua jalur di blok ini berakhir dengan return: rencana selalu
	// ditampilkan ke pengguna dulu dan kode belum dibuat.
	if needPlanning {
		// Aturan 3: jawaban ambigu atau minim informasi ditanyakan ke manusia, bukan diriset.
		if dialog.QnARounds < maxQnARounds || qnaInput.RequireBasics {
			enough, more, checkErr := ai.CheckAnswers(ctx, qnaInput)
			if checkErr != nil {
				if ctx.Err() != nil {
					return
				}
				fmt.Println("err (from COORDINATOR answer check): ", checkErr)
				finishWithChatError(ai.BusyMessage(checkErr, "Coordinator", "AI Coordinator gagal memeriksa jawabanmu. Coba lagi."), nil)
				return
			}
			// Batas putaran tidak memotong selama tema, warna, atau mekanisme belum ada.
			if !enough && (more.Missing || dialog.QnARounds < maxQnARounds) {
				questions := ai.FormatQuestions(more)
				if qnaInput.RequireBasics && !more.Missing {
					questions += " Ketik \"buat sekarang\" kalau sudah cukup."
				}
				finish(outcome{Reply: questions, Decision: "qna", Log: "Jawaban belum cukup; Coordinator bertanya lagi tanpa riset"})
				return
			}
		}

		// Mode "tanpa riset" melewati Researcher dan tidak memakai jatah riset.
		research := aitypes.ResearchResult{Sources: []aitypes.ResearchSource{}}
		if settings.ResearchMode != "none" {
			// Jatah riset dipakai tepat sebelum riset. Balasan "chat" tidak mengubah tahap percakapan,
			// jadi pengguna bisa melanjutkan dari titik yang sama setelah jatahnya kembali.
			if allowed, quotaErr := database.TakeResearchQuota(accountID); quotaErr != nil || !allowed {
				reply := fmt.Sprintf("Batas %d riset per hari sudah habis. Kirim lagi pesan terakhirmu setelah pukul 00.00 WIB untuk melanjutkan.", database.MaxResearchPerDay)
				if quotaErr != nil {
					fmt.Println("err (from SUPABASE research quota): ", quotaErr)
					reply = "Gagal memeriksa batas riset harian. Kirim lagi pesan terakhirmu."
				}
				finishWithChatError(reply, nil)
				return
			}

			query, err := ai.ResearchQuestion(ctx, ai.ResearchQuestionInput{
				CurrentPrompt:  text,
				ChatHistory:    modelHistory,
				ChatSummary:    chatSummary,
				Brainstormings: brainstormings,
			})
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				fmt.Println("err (from COORDINATOR research brief): ", err)
				finishWithChatError(ai.BusyMessage(err, "Coordinator", "AI Coordinator gagal menyiapkan research. Coba lagi."), nil)
				return
			}
			if err := setProjectProcess(st, id, r.Header.Get("X-Account-ID"), "researcher"); err != nil {
				fmt.Println("err (from PROJECT process update): ", err)
				finishWithChatError("Gagal memperbarui status Researcher. Coba lagi.", nil)
				return
			}
			research, err = ai.Research(ctx, ai.ResearcherInput{
				ProjectTitle:   projectTitle,
				ProjectName:    projectName,
				Query:          query,
				CurrentPrompt:  text,
				ChatHistory:    modelHistory,
				ChatSummary:    chatSummary,
				Brainstormings: brainstormings,
				Deep:           settings.ResearchMode == "deep",
			})
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				fmt.Println("err (from RESEARCHER): ", err)
				if errors.Is(err, ai.ErrResearchSearchUnavailable) {
					finishWithChatError("AI Researcher belum bisa mengakses Tavily Search. Pastikan TAVILY_API_KEY benar dan kuota Tavily tersedia, lalu coba lagi.", nil)
					return
				}
				finishWithChatError("AI Researcher gagal mengambil hasil Tavily. Coba lagi.", nil)
				return
			}
			researchResultID, err := database.CreateResearchResult(accountID, research)
			if err != nil {
				fmt.Println("err (from SUPABASE research save): ", err)
				finishWithChatError("Gagal menyimpan hasil research. Coba lagi.", nil)
				return
			}
			researchID = &researchResultID
		}
		if err := setProjectProcess(st, id, r.Header.Get("X-Account-ID"), "coordinator_summarize"); err != nil {
			fmt.Println("err (from PROJECT process update): ", err)
			finishWithChatError("Gagal memperbarui status Coordinator. Coba lagi.", researchID)
			return
		}
		plan, _, err = ai.Coordinate(ctx, ai.CoordinatorInput{
			CurrentPrompt:  text,
			ChatHistory:    modelHistory,
			ChatSummary:    chatSummary,
			Brainstormings: brainstormings,
			Research:       research,
			AllowQuestions: dialog.QnARounds < maxQnARounds,
		})
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			fmt.Println("err (from COORDINATOR): ", err)
			finishWithChatError(ai.BusyMessage(err, "Coordinator", "Gagal menyusun rencana setelah research. Coba tulis ulang permintaanmu."), researchID)
			return
		}
		if planningBytes, marshalErr := json.Marshal(plan); marshalErr == nil {
			if pid, saveErr := database.CreatePlan(accountID, string(planningBytes)); saveErr == nil {
				planID = &pid
			} else {
				fmt.Println("err (from SUPABASE plan save): ", saveErr)
			}
		}

		if len(plan.Questions) > 0 {
			finish(outcome{Reply: ai.FormatQuestions(ai.QnAResult{Questions: plan.Questions}), Decision: "qna", ResearchID: researchID, PlanID: planID, Log: "Coordinator butuh informasi tambahan dari pengguna"})
			return
		}
		if planID == nil {
			finishWithChatError("Gagal menyimpan rencana untuk persetujuan. Coba lagi.", researchID)
			return
		}
		finish(outcome{
			Reply:      ai.FormatPlanApproval(plan),
			Decision:   "plan_approval",
			ResearchID: researchID,
			PlanID:     planID,
			Pending:    plan.AdditionalFeatures,
			Plan:       &plan,
			Log:        "Coordinator menunggu persetujuan rencana",
		})
		return
	}

	// Sampai di sini hanya jalur "pengguna sudah menyetujui rencana".

	// Satu persetujuan rencana memakai satu jatah kode; revisi otomatis di dalamnya tidak dihitung lagi.
	// Kalau jatah habis, rencana tetap menunggu supaya pengguna bisa menyetujuinya lagi nanti.
	if plan.Approach == aitypes.ApproachDirect {
		allowed, quotaErr := database.TakeCodeQuota(accountID)
		if quotaErr != nil || !allowed {
			reply := fmt.Sprintf("Batas %d pembuatan kode per hari sudah habis. Rencanamu tetap tersimpan. Balas \"setuju\" lagi setelah pukul 00.00 WIB.", database.MaxCodePerDay)
			if quotaErr != nil {
				fmt.Println("err (from SUPABASE code quota): ", quotaErr)
				reply = "Gagal memeriksa batas pembuatan kode harian. Rencanamu tetap tersimpan. Balas \"setuju\" lagi untuk mencoba."
			}
			if len(dialog.Pending) > 0 {
				reply += " Sebutkan lagi fitur tambahan yang kamu setujui."
			}
			finish(outcome{
				Reply:      reply,
				Decision:   "plan_approval",
				ResearchID: dialog.ResearchID,
				PlanID:     dialog.PlanID,
				Pending:    dialog.Pending,
				Log:        "Kode belum dibuat: jatah harian habis atau tidak bisa diperiksa",
			})
			return
		}
	}

	finalReply := plan.Reply
	var approvedDraft *types.Draft
	previousDraftID := ""
	createdDraftID := ""
	if plan.Approach == aitypes.ApproachDirect {
		approved := false
		revisionFeedback := ""
		var code string
		const maxRevisionAttempts = 3
		for attempt := 1; attempt <= maxRevisionAttempts; attempt++ {
			if err := setProjectProcess(st, id, r.Header.Get("X-Account-ID"), "code_specialist"); err != nil {
				fmt.Println("err (from PROJECT process update): ", err)
				finishWithChatError("Gagal memperbarui status Code Specialist. Coba lagi.", researchID)
				return
			}
			fmt.Printf("CODE SPECIALIST: mulai menulis dan memeriksa kode untuk project %q (id=%s, attempt=%d)\n", projectName, id, attempt)
			code, err = ai.GenerateCodeSpecialist(ctx, ai.CodeSpecialistInput{
				Plan:             &plan,
				CurrentCode:      currentCode,
				RevisionFeedback: revisionFeedback,
			})
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				fmt.Println("err (from CODE SPECIALIST): ", err)
				finishWithChatError(ai.BusyMessage(err, "Code Specialist", "AI Code Specialist gagal membuat draf. Coba lagi."), researchID)
				return
			}

			if validationError := common.ValidateCode(code); validationError != "" {
				revisionFeedback = "Validasi dasar HTML gagal: " + validationError
				continue
			}

			if err := setProjectProcess(st, id, r.Header.Get("X-Account-ID"), "coordinator_review"); err != nil {
				fmt.Println("err (from PROJECT process update): ", err)
				finishWithChatError("Gagal memperbarui status review Coordinator. Coba lagi.", researchID)
				return
			}
			review, reviewErr := ai.ReviewGeneratedCode(ctx, ai.CoordinatorCodeReviewInput{
				CurrentPrompt:  text,
				ChatHistory:    modelHistory,
				ChatSummary:    chatSummary,
				Brainstormings: brainstormings,
				Plan:           plan,
				Code:           code,
			})
			if reviewErr != nil {
				if ctx.Err() != nil {
					return
				}
				finishWithChatError(ai.BusyMessage(reviewErr, "Coordinator", "AI Coordinator gagal memeriksa kesesuaian draf. Coba lagi."), researchID)
				return
			}
			if !review.Approved {
				revisionFeedback = review.Feedback
				continue
			}
			approved = true
			finalReply = review.Reply
			if !settings.ExplainAfterCreation {
				finalReply = "Draf siap dan tampil di Preview. Tekan Simpan ke Project untuk menyimpannya."
			} else if finalReply == "" {
				finalReply = "Draf sudah diperiksa dan tampil di Preview. Tekan Simpan ke Project untuk menyimpannya."
			}
			break
		}
		if !approved {
			finishWithChatError("Code Specialist sudah mencoba beberapa revisi, tetapi draf belum lolos validasi atau belum sesuai dengan permintaanmu. Kirim arahan yang lebih spesifik lalu coba lagi.", researchID)
			return
		}
		st.Mu.Lock()
		if current := project.FindProject(st, id, r.Header.Get("X-Account-ID")); current != nil && current.Draft != nil {
			previousDraftID = current.Draft.GeneratedCodeID
		}
		st.Mu.Unlock()
		generatedCodeID, saveErr := database.CreateGeneratedCode(accountID, id, code, true)
		if saveErr != nil {
			fmt.Println("err (from SUPABASE draft code save): ", saveErr)
			finishWithChatError("Gagal menyimpan draf kode ke Supabase. Coba lagi.", researchID)
			return
		}
		createdDraftID = generatedCodeID
		approvedDraft = &types.Draft{HTML: code, Prompt: plan.Summary, GeneratedCodeID: generatedCodeID}
	}

	st.Mu.Lock()
	p = project.FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		st.Mu.Unlock()
		if createdDraftID != "" {
			if deleteErr := database.DeleteGeneratedDraft(accountID, createdDraftID); deleteErr != nil {
				fmt.Println("err (from SUPABASE unused draft delete): ", deleteErr)
			}
		}
		processFinished = true
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	p.Process = ""
	p.Plan = &plan
	p.PlanApproved = approvedDraft != nil
	if approvedDraft != nil {
		p.Draft = approvedDraft
	}
	p.Msgs = append(p.Msgs, types.Chat{R: "a", T: finalReply})
	if len(p.ConversationTurns) > 0 {
		idx := len(p.ConversationTurns) - 1
		decision := string(plan.Approach)
		if approvedDraft != nil {
			decision = "draft_ready"
		}
		p.ConversationTurns[idx].AI = &types.ConversationAI{
			Reply:            finalReply,
			Decision:         decision,
			PlanID:           planID,
			ResearchResultID: researchID,
		}
	}
	if approvedDraft != nil {
		project.AddLog(p, "Research selesai; Code Specialist membuat dan memeriksa draf; Coordinator menyetujuinya")
	} else {
		project.AddLog(p, "Research selesai; Coordinator menyusun rencana")
	}
	turns := append([]types.ConversationTurn(nil), p.ConversationTurns...)
	snapshot := *p
	st.Mu.Unlock()
	processFinished = true
	if previousDraftID != "" && createdDraftID != "" {
		if deleteErr := database.DeleteGeneratedDraft(accountID, previousDraftID); deleteErr != nil {
			fmt.Println("err (from SUPABASE old draft delete): ", deleteErr)
		}
	}
	if err := database.UpdateConversationChat(accountID, conversationID, turns); err != nil {
		fmt.Println("err (from SUPABASE conversation update): ", err)
	}
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: snapshot})
	summarizeAsync(st, id, accountID, conversationID, len(turns)-1)
}

// StopChat mencatat penghentian proses di chat dan log.
func StopChat(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := project.ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := project.FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	p.Process = ""
	p.Msgs = append(p.Msgs, types.Chat{R: "c", T: "Proses dihentikan."})
	project.AddLog(p, "Proses dihentikan pengguna")
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// ApprovePlan menolak alur persetujuan rencana lama; draf kini dibuat dan diperiksa otomatis.
func ApprovePlan(st *types.Store, w http.ResponseWriter, r *http.Request) {
	common.WriteError(w, http.StatusGone, "Persetujuan rencana sudah diganti dengan pemeriksaan Code Specialist dan review Coordinator.")
}
