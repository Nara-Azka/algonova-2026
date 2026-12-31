package project

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/types"
)

// versionsFromRecords mengubah baris ai_result menjadi daftar versi untuk tampilan.
// Nomor versi mengikuti urutan waktu. Tidak ada keterangan, hanya nomor dan waktu.
func versionsFromRecords(recs []types.VersionRecord) []types.Version {
	out := make([]types.Version, 0, len(recs))
	for i, rec := range recs {
		t := time.Now()
		if parsed, err := time.Parse(time.RFC3339Nano, rec.CreatedAt); err == nil {
			t = parsed
		}
		out = append(out, types.Version{N: i + 1, Time: FormatVersionTime(t)})
	}
	return out
}

// groupVersions mengelompokkan baris versi per project_id.
func groupVersions(recs []types.VersionRecord) map[string][]types.VersionRecord {
	out := map[string][]types.VersionRecord{}
	for _, rec := range recs {
		out[rec.ProjectID] = append(out[rec.ProjectID], rec)
	}
	return out
}

// RestoreVersion menampilkan lagi kode versi lama: project hanya diarahkan ke kode itu,
// tanpa menyalin kode dan tanpa menambah versi.
func RestoreVersion(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	if !ok {
		common.WriteError(w, http.StatusBadRequest, "ID proyek tidak valid.")
		return
	}
	var req types.RestoreRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || req.Version < 1 {
		common.WriteError(w, http.StatusBadRequest, "Nomor versi tidak valid.")
		return
	}
	accountID := r.Header.Get("X-Account-ID")

	st.Mu.Lock()
	defer st.Mu.Unlock()
	p := FindProject(st, id, accountID)
	if p == nil {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	if p.Process != "" {
		common.WriteError(w, http.StatusConflict, "AI masih bekerja. Tunggu selesai atau hentikan prosesnya dulu.")
		return
	}
	if p.Draft != nil {
		common.WriteError(w, http.StatusConflict, "Ada draf yang belum diputuskan. Terapkan atau buang draf dulu.")
		return
	}
	if p.CodeID == "" {
		common.WriteError(w, http.StatusConflict, "Proyek ini belum punya hasil untuk dipulihkan.")
		return
	}

	recs, err := database.ListVersions(accountID, p.ID)
	if err != nil {
		fmt.Println("err (from SUPABASE version list): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal mengambil daftar versi.")
		return
	}
	if req.Version > len(recs) {
		common.WriteError(w, http.StatusNotFound, "Versi tidak ditemukan.")
		return
	}
	code, err := database.GetCodeByID(accountID, recs[req.Version-1].CodeID)
	if err != nil {
		fmt.Println("err (from SUPABASE version code): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal mengambil kode versi itu.")
		return
	}
	if msg := common.ValidateCode(code); msg != "" {
		common.WriteError(w, http.StatusConflict, "Kode versi itu tidak valid: "+msg)
		return
	}
	codeID := recs[req.Version-1].CodeID
	if err := database.UpdateProject(accountID, p.ID, map[string]any{"current_code_id": codeID}); err != nil {
		fmt.Println("err (from SUPABASE restore project): ", err)
		common.WriteError(w, http.StatusInternalServerError, "Gagal menjadikan versi itu sebagai hasil.")
		return
	}
	p.CodeID = codeID
	p.Ver = versionsFromRecords(recs)
	p.Code = &code
	p.HasResult = true
	p.Key++
	AddLog(p, "Versi "+common.Itoa(req.Version)+" ditampilkan")
	common.WriteJSON(w, http.StatusOK, types.ApplyResponse{OK: true, Project: *p})
}

// GetVersionCode mengirim kode satu versi untuk diekspor, tanpa mengubah project.
func GetVersionCode(st *types.Store, w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(r)
	n, err := strconv.Atoi(r.PathValue("n"))
	if !ok || err != nil || n < 1 {
		common.WriteError(w, http.StatusBadRequest, "Proyek atau nomor versi tidak valid.")
		return
	}
	accountID := r.Header.Get("X-Account-ID")
	st.Mu.Lock()
	found := FindProject(st, id, accountID) != nil
	st.Mu.Unlock()
	if !found {
		common.WriteError(w, http.StatusNotFound, "Proyek tidak ditemukan.")
		return
	}
	recs, err := database.ListVersions(accountID, id)
	if err != nil {
		fmt.Println("err (from SUPABASE version list): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal mengambil daftar versi.")
		return
	}
	if n > len(recs) {
		common.WriteError(w, http.StatusNotFound, "Versi tidak ditemukan.")
		return
	}
	code, err := database.GetCodeByID(accountID, recs[n-1].CodeID)
	if err != nil {
		fmt.Println("err (from SUPABASE version code): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Gagal mengambil kode versi itu.")
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]string{"code": code})
}
