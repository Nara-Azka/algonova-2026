package project

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/types"
)

func ParseID(r *http.Request) (string, bool) {
	id := r.PathValue("id")
	return id, len(id) == 36
}

// ListProjects menyusun daftar proyek dari tabel project milik akun aktif.
func ListProjects(st *types.Store, w http.ResponseWriter, r *http.Request) {
	accountID := r.Header.Get("X-Account-ID")
	records, err := database.ListProjects(accountID)
	if err != nil {
		fmt.Println("err (from SUPABASE project list): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal mengambil daftar project dari Supabase.")
		return
	}

	// Versi kode permanen (ai_result). Gagal membaca tidak menghentikan daftar proyek.
	versionRecords, verErr := database.ListVersions(accountID, "")
	if verErr != nil {
		fmt.Println("err (from SUPABASE version list): ", verErr)
	}
	versionsByProject := groupVersions(versionRecords)

	// Draf yang belum disimpan dibaca lagi, supaya tetap ada setelah server restart.
	drafts, draftErr := database.ListDrafts(accountID)
	if draftErr != nil {
		fmt.Println("err (from SUPABASE draft list): ", draftErr)
	}

	st.Mu.Lock()
	if len(records) == 0 {
		var initial *types.Project
		for i := range st.Projects {
			if st.Projects[i].Fresh && st.Projects[i].AccountID == accountID {
				initial = &st.Projects[i]
				break
			}
		}
		if initial == nil {
			st.Projects = append(st.Projects, NewProject(accountID, NewProjectID(), "Karya baru"))
			initial = &st.Projects[len(st.Projects)-1]
		}
		projects := []types.Project{*initial}
		st.Mu.Unlock()
		common.WriteJSON(w, http.StatusOK, types.ProjectsResponse{Projects: projects})
		return
	}

	localByID := make(map[string]int, len(st.Projects))
	for i := range st.Projects {
		if st.Projects[i].AccountID == accountID {
			localByID[st.Projects[i].ID] = i
		}
	}
	projects := make([]types.Project, 0, len(records))
	for _, record := range records {
		idx, exists := localByID[record.ProjectID]
		if !exists {
			st.Projects = append(st.Projects, NewProject(accountID, record.ProjectID, record.Title))
			idx = len(st.Projects) - 1
		}
		p := &st.Projects[idx]
		p.Name = record.Title
		p.ProjectName = record.ProjectName
		p.Rt = record.Title
		p.Ct = record.Conversation.ChatContext
		p.ConversationID = record.Conversation.ConversationID
		p.ConversationTurns = record.Conversation.Chat
		p.Msgs = conversationMessages(record.Conversation.Chat)
		p.Fresh = false
		p.CodeID = ""
		if record.CurrentCodeID != nil {
			p.CodeID = *record.CurrentCodeID
		}
		p.HasResult = p.CodeID != ""
		if len(p.Ver) == 0 && p.HasResult {
			p.Ver = versionsFromRecords(versionsByProject[p.ID])
		}
		if !p.HasResult {
			p.Code = nil
		}
		if d, ada := drafts[p.ID]; ada && p.Draft == nil && d.GeneratedCodeID != p.CodeID {
			p.Draft = &d
		}
		projects = append(projects, *p)
	}
	// Pertahankan proyek milik akun lain.
	for _, other := range st.Projects {
		if other.AccountID != accountID {
			projects = append(projects, other)
		}
	}
	st.Projects = projects
	projects = ownProjects(st, accountID)
	st.Mu.Unlock()
	common.WriteJSON(w, http.StatusOK, types.ProjectsResponse{Projects: projects})
}

func conversationMessages(turns []types.ConversationTurn) []types.Chat {
	msgs := make([]types.Chat, 0, len(turns)*2)
	for _, turn := range turns {
		if turn.User.Chat != "" {
			msgs = append(msgs, types.Chat{R: "u", T: turn.User.Chat})
		}
		if turn.AI != nil && turn.AI.Reply != "" {
			msgs = append(msgs, types.Chat{R: "a", T: turn.AI.Reply})
		}
	}
	return msgs
}

// GetProject mengirim satu proyek berdasarkan id.
func GetProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// GetProjectResult mengambil kode terapan dari ai_generated_code milik akun aktif.
func GetProjectResult(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	projectName := p.ProjectName
	codeID := p.CodeID
	st.Mu.Unlock()

	if codeID == "" {
		common.WriteError(w, http.StatusNotFound, "Kode hasil untuk proyek ini belum tersedia.")
		return
	}
	code, err := database.GetCodeByID(r.Header.Get("X-Account-ID"), codeID)
	if err != nil {
		fmt.Println("err (from SUPABASE project result): ", err)
		common.WriteError(w, http.StatusNotFound, "Kode hasil untuk proyek ini tidak ditemukan.")
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]string{"code": code, "projectName": projectName})
}

// CreateProject membuat proyek "Karya baru" di urutan paling atas.
func CreateProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := NewProject(r.Header.Get("X-Account-ID"), NewProjectID(), "Karya baru")
	st.Projects = append([]types.Project{p}, st.Projects...)
	common.WriteJSON(w, http.StatusCreated, types.ProjectResponse{Project: p})
}

// SetupProject menyimpan Project title dan project-name sebelum chat pertama.
func SetupProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.ProjectSetupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	title, titleErr := common.ValidateTitle(req.Title)
	projectName, nameErr := common.ValidateProjectName(req.ProjectName)
	if titleErr != "" || nameErr != "" {
		if titleErr != "" {
			common.WriteError(w, http.StatusBadRequest, titleErr)
		} else {
			common.WriteError(w, http.StatusBadRequest, nameErr)
		}
		return
	}

	st.Mu.Lock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if !p.Fresh {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusConflict, "Informasi awal project sudah disimpan.")
		return
	}
	accountID := r.Header.Get("X-Account-ID")
	conversationID, err := database.CreateProject(accountID, p.ID, projectName, title)
	if err != nil {
		fmt.Println("err (from SUPABASE project create): ", err)
		st.Mu.Unlock()
		common.WriteError(w, http.StatusInternalServerError, "Gagal menyimpan project ke Supabase.")
		return
	}
	p.Name = title
	p.Ct = title
	p.Rt = title
	p.ProjectName = projectName
	p.ConversationID = conversationID
	p.ConversationTurns = []types.ConversationTurn{}
	p.Fresh = false
	project := *p
	st.Mu.Unlock()
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: project})
}

// RenameTitle mengganti judul Chat (ct) atau Hasil (rt) setelah validasi.
func RenameTitle(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.TitleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if !common.ValidateSection(req.Section) {
		common.WriteError(w, http.StatusBadRequest, "Bagian sidebar tidak valid.")
		return
	}
	var clean, msg string
	if req.Section == "project" {
		clean, msg = common.ValidateProjectName(req.Value)
	} else {
		clean, msg = common.ValidateTitle(req.Value)
	}
	if msg != "" {
		common.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Fresh {
		common.WriteError(w, http.StatusConflict, "Isi Project title dan project-name lebih dulu.")
		return
	}
	accountID := r.Header.Get("X-Account-ID")
	var err error
	switch req.Section {
	case "project":
		err = database.UpdateProject(accountID, p.ID, map[string]any{"project_name": clean})
	case "res":
		err = database.UpdateProject(accountID, p.ID, map[string]any{"title": clean})
	default:
		err = database.UpdateConversationMetadata(accountID, p.ConversationID, map[string]string{"chat_context": clean})
	}
	if err != nil {
		fmt.Println("err (from SUPABASE rename): ", err)
		common.WriteError(w, http.StatusInternalServerError, "Gagal menyimpan nama baru.")
		return
	}
	switch req.Section {
	case "project":
		p.ProjectName = clean
	case "res":
		p.Rt = clean
	default:
		p.Ct = clean
	}
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// DeleteProject menghapus proyek. Jika daftar jadi kosong, satu "Karya baru" dibuat.
func DeleteProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	found := false
	kept := make([]types.Project, 0, len(st.Projects))
	for _, p := range st.Projects {
		if p.ID == id && p.AccountID == r.Header.Get("X-Account-ID") {
			found = true
			continue
		}
		kept = append(kept, p)
	}
	if !found {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	for _, p := range st.Projects {
		if p.ID == id && p.AccountID == r.Header.Get("X-Account-ID") && p.ConversationID != "" {
			if err := database.DeleteProject(r.Header.Get("X-Account-ID"), p.ConversationID, p.ConversationTurns); err != nil {
				common.WriteError(w, http.StatusServiceUnavailable, "Gagal menghapus project dari Supabase.")
				return
			}
			break
		}
	}
	st.Projects = kept
	owner := r.Header.Get("X-Account-ID")
	if len(ownProjects(st, owner)) == 0 {
		st.Projects = append(st.Projects, NewProject(owner, NewProjectID(), "Karya baru"))
	}
	common.WriteJSON(w, http.StatusOK, types.ProjectsResponse{Projects: ownProjects(st, owner)})
}

// ApplyDraft menerapkan draft setelah 1 detik. Draft yang mengandung kata "error" gagal sekali.
func ApplyDraft(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}

	st.Mu.Lock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Draft == nil {
		st.Mu.Unlock()
		common.WriteError(w, http.StatusBadRequest, "Tidak ada draft untuk diterapkan.")
		return
	}
	AddLog(p, "Menerapkan draft...")
	st.Mu.Unlock()

	select {
	case <-time.After(1000 * time.Millisecond):
	case <-r.Context().Done():
		return
	}

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p = FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil || p.Draft == nil {
		common.WriteError(w, http.StatusConflict, "Draft sudah tidak ada.")
		return
	}

	if p.Draft.Fail && !p.Draft.Tried {
		p.Draft.Tried = true
		AddLog(p, "Gagal menerapkan: layanan tidak merespons")
		common.WriteJSON(w, http.StatusOK, types.ApplyResponse{
			OK:      false,
			Retry:   true,
			Error:   "Gagal menerapkan perubahan: layanan tidak merespons.",
			Project: *p,
		})
		return
	}

	if codeMsg := common.ValidateCode(p.Draft.HTML); codeMsg != "" {
		AddLog(p, "Gagal menerapkan: kode preview tidak valid")
		common.WriteJSON(w, http.StatusOK, types.ApplyResponse{
			OK:      false,
			Error:   "Kode preview tidak valid: " + codeMsg,
			Project: *p,
		})
		return
	}

	code := p.Draft.HTML
	accountID := r.Header.Get("X-Account-ID")
	if accountID == "" {
		common.WriteError(w, http.StatusUnauthorized, "Akun tidak ditemukan.")
		return
	}
	codeID := p.Draft.GeneratedCodeID
	if p.Draft.GeneratedCodeID != "" {
		if err := database.ApplyGeneratedCode(accountID, p.Draft.GeneratedCodeID, code); err != nil {
			common.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui draft kode di database.")
			return
		}
	} else {
		newID, err := database.CreateGeneratedCode(accountID, p.ID, code, false)
		if err != nil {
			common.WriteError(w, http.StatusInternalServerError, "Gagal menyimpan kode hasil ke database.")
			return
		}
		codeID = newID
	}
	if err := database.UpdateProject(accountID, p.ID, map[string]any{"current_code_id": codeID}); err != nil {
		fmt.Println("err (from SUPABASE current code): ", err)
		common.WriteError(w, http.StatusInternalServerError, "Gagal menjadikan draft sebagai hasil. Coba lagi.")
		return
	}
	p.CodeID = codeID
	p.Code = &code
	p.HasResult = true
	p.Key++
	// Nomor versi dicatat permanen supaya kode bisa dipulihkan setelah server restart.
	n := len(p.Ver) + 1
	if err := database.CreateVersion(accountID, "v"+common.Itoa(n), codeID); err != nil {
		fmt.Println("err (from SUPABASE version save): ", err)
	}
	p.Ver = append(p.Ver, types.Version{
		N:    n,
		Time: FormatVersionTime(time.Now()),
	})
	p.Draft = nil
	AddLog(p, "Versi "+common.Itoa(len(p.Ver))+" diterapkan")
	common.WriteJSON(w, http.StatusOK, types.ApplyResponse{OK: true, Project: *p})
}

// DiscardDraft membuang draft yang belum diterapkan.
func DiscardDraft(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Draft == nil {
		common.WriteError(w, http.StatusBadRequest, "Tidak ada draft untuk dibuang.")
		return
	}
	if p.Draft.GeneratedCodeID != "" {
		accountID := r.Header.Get("X-Account-ID")
		if accountID == "" {
			common.WriteError(w, http.StatusUnauthorized, "Akun tidak ditemukan.")
			return
		}
		if err := database.DeleteGeneratedDraft(accountID, p.Draft.GeneratedCodeID); err != nil {
			common.WriteError(w, http.StatusServiceUnavailable, "Gagal menghapus draft kode dari Supabase.")
			return
		}
	}
	p.Draft = nil
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// ReportPreviewError mencatat error dari skrip GUARD ke log proyek.
func ReportPreviewError(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.PreviewErrorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if req.Massage == "" {
		req.Massage = "Unknown error"
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id, r.Header.Get("X-Account-ID"))
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	AddLog(p, "Error: "+req.Massage)
	common.WriteJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// SaveProject memastikan data proyek tersimpan ke file.
func SaveProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	if FindProject(st, id, r.Header.Get("X-Account-ID")) == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	common.WriteJSON(w, http.StatusOK, types.SaveResponse{Saved: true})
}

// ownProjects mengembalikan proyek milik satu akun. Pemanggil harus memegang st.Mu.
func ownProjects(st *types.Store, accountID string) []types.Project {
	out := []types.Project{}
	for _, p := range st.Projects {
		if p.AccountID == accountID {
			out = append(out, p)
		}
	}
	return out
}
