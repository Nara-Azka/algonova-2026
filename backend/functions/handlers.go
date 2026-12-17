package functions

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"ai-tool-builder/types"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, types.ErrorResponse{Error: msg})
}

func parseID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// ListProjects mengirim semua proyek.
func ListProjects(st *types.Store, w http.ResponseWriter, r *http.Request) {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	projects := st.Projects
	if projects == nil {
		projects = []types.Project{}
	}
	writeJSON(w, http.StatusOK, types.ProjectsResponse{Projects: projects})
}

// GetProject mengirim satu proyek berdasarkan id.
func GetProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// CreateProject membuat proyek "Karya baru" di urutan paling atas.
func CreateProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	st.NextID++
	p := NewProject(st.NextID, "Karya baru")
	st.Projects = append([]types.Project{p}, st.Projects...)
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan proyek.")
		return
	}
	writeJSON(w, http.StatusCreated, types.ProjectResponse{Project: p})
}

// RenameTitle mengganti judul Chat (ct) atau Hasil (rt) setelah validasi.
func RenameTitle(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.TitleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if !ValidateSection(req.Section) {
		writeError(w, http.StatusBadRequest, "Bagian sidebar tidak valid.")
		return
	}
	clean, msg := ValidateTitle(req.Value)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if req.Section == "res" {
		p.Rt = clean
	} else {
		p.Ct = clean
	}
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan judul.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// DeleteProject menghapus proyek. Jika daftar jadi kosong, satu "Karya baru" dibuat.
func DeleteProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	found := false
	kept := make([]types.Project, 0, len(st.Projects))
	for _, p := range st.Projects {
		if p.ID == id {
			found = true
			continue
		}
		kept = append(kept, p)
	}
	if !found {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	st.Projects = kept
	if len(st.Projects) == 0 {
		st.NextID++
		st.Projects = []types.Project{NewProject(st.NextID, "Karya baru")}
	}
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menghapus proyek.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectsResponse{Projects: st.Projects})
}

// SendMessage menyimpan pesan pengguna, menunggu 1,4 detik, lalu memberi balasan AI tiruan.
// Jika permintaan dibatalkan (tombol Stop), balasan tidak dibuat.
func SendMessage(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	text, msg := ValidateMessage(req.Text)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	st.Mu.Lock()
	p := FindProject(st, id)
	if p == nil {
		st.Mu.Unlock()
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Fresh {
		p.Name = ShortName(text)
		p.Fresh = false
	}
	p.Msgs = append(p.Msgs, types.Message{R: "u", T: text})
	AddLog(p, "Permintaan dikirim ke AI")
	if err := SaveStore(st); err != nil {
		st.Mu.Unlock()
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan pesan.")
		return
	}
	st.Mu.Unlock()

	select {
	case <-time.After(1400 * time.Millisecond):
	case <-r.Context().Done():
		return
	}

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p = FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	reply := MockReply(p, text)
	p.Msgs = append(p.Msgs, reply)
	if p.Draft != nil {
		AddLog(p, "Draft dibuat (belum diterapkan)")
	} else {
		AddLog(p, "Jawaban diterima")
	}
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan balasan.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// StopMessage mencatat penghentian proses di chat dan log.
func StopMessage(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	p.Msgs = append(p.Msgs, types.Message{R: "c", T: "Proses dihentikan."})
	AddLog(p, "Proses dihentikan pengguna")
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan status stop.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// ApplyDraft menerapkan draft setelah 1 detik. Draft yang mengandung kata "error" gagal sekali.
func ApplyDraft(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}

	st.Mu.Lock()
	p := FindProject(st, id)
	if p == nil {
		st.Mu.Unlock()
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Draft == nil {
		st.Mu.Unlock()
		writeError(w, http.StatusBadRequest, "Tidak ada draft untuk diterapkan.")
		return
	}
	AddLog(p, "Menerapkan draft...")
	if err := SaveStore(st); err != nil {
		st.Mu.Unlock()
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan status.")
		return
	}
	st.Mu.Unlock()

	select {
	case <-time.After(1000 * time.Millisecond):
	case <-r.Context().Done():
		return
	}

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p = FindProject(st, id)
	if p == nil || p.Draft == nil {
		writeError(w, http.StatusConflict, "Draft sudah tidak ada.")
		return
	}

	if p.Draft.Fail && !p.Draft.Tried {
		p.Draft.Tried = true
		AddLog(p, "Gagal menerapkan: layanan tidak merespons")
		_ = SaveStore(st)
		writeJSON(w, http.StatusOK, types.ApplyResponse{
			OK:      false,
			Retry:   true,
			Error:   "Gagal menerapkan perubahan: layanan tidak merespons.",
			Project: *p,
		})
		return
	}

	if codeMsg := ValidateCode(p.Draft.HTML); codeMsg != "" {
		AddLog(p, "Gagal menerapkan: kode preview tidak valid")
		_ = SaveStore(st)
		writeJSON(w, http.StatusOK, types.ApplyResponse{
			OK:      false,
			Error:   "Kode preview tidak valid: " + codeMsg,
			Project: *p,
		})
		return
	}

	code := p.Draft.HTML
	p.Code = &code
	p.Key++
	p.Ver = append(p.Ver, types.Version{
		N:    len(p.Ver) + 1,
		Time: FormatVersionTime(time.Now()),
		Sum:  p.Draft.Prompt,
	})
	p.Draft = nil
	AddLog(p, "Versi "+itoa(len(p.Ver))+" diterapkan")
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan versi.")
		return
	}
	writeJSON(w, http.StatusOK, types.ApplyResponse{OK: true, Project: *p})
}

// DiscardDraft membuang draft yang belum diterapkan.
func DiscardDraft(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	p.Draft = nil
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal membuang draft.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// SaveLayout mencatat perubahan tata letak Preview ke chat dan log.
func SaveLayout(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	p.Msgs = append(p.Msgs, types.Message{R: "c", T: "Perubahan tata letak Preview disimpan dan dikirim ke AI sebagai konteks."})
	AddLog(p, "Perubahan tata letak dikirim ke AI")
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan perubahan tata letak.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// ReportPreviewError mencatat error dari skrip GUARD ke log proyek.
func ReportPreviewError(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.PreviewErrorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if req.Message == "" {
		req.Message = "Unknown error"
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	AddLog(p, "Error: "+req.Message)
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan log error.")
		return
	}
	writeJSON(w, http.StatusOK, types.ProjectResponse{Project: *p})
}

// SaveProject memastikan data proyek tersimpan ke file.
func SaveProject(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	st.Mu.Lock()
	defer st.Mu.Unlock()
	if FindProject(st, id) == nil {
		writeError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if err := SaveStore(st); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan data.")
		return
	}
	writeJSON(w, http.StatusOK, types.SaveResponse{Saved: true})
}
