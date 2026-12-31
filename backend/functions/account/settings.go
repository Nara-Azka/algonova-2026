package account

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
)

const (
	maxCallName     = 25
	maxInstructions = 1000
)

func settingsUnavailable(w http.ResponseWriter, err error) {
	fmt.Println("err (from SETTINGS): ", err)
	common.WriteError(w, http.StatusServiceUnavailable, "Pengaturan tidak bisa diakses. Coba lagi.")
}

// GetSettings mengembalikan identitas akun, pemakaian hari ini, dan pengaturannya.
func GetSettings(st *types.Store, w http.ResponseWriter, r *http.Request) {
	accountID := r.Header.Get("X-Account-ID")
	settings, saved, err := database.GetSettings(accountID)
	if err != nil {
		settingsUnavailable(w, err)
		return
	}
	usage, err := database.GetUsage(accountID)
	if err != nil {
		settingsUnavailable(w, err)
		return
	}
	common.WriteJSON(w, http.StatusOK, types.SettingsResponse{
		ID: accountID, Username: r.Header.Get("X-Username"), Email: r.Header.Get("X-Email"),
		Usage: usage, Saved: saved, Settings: settings,
	})
}

// cleanText membuang karakter kontrol (kecuali baris baru) dan spasi di ujung.
func cleanText(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, text))
}

// UpdateSettings menyimpan hanya pengaturan yang dikirim.
func UpdateSettings(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Theme                *string `json:"theme"`
		FontSize             *string `json:"font_size"`
		UserCallName         *string `json:"user_call_name"`
		CustomInstructions   *string `json:"custom_instructions"`
		ResearchMode         *string `json:"research_mode"`
		ExplainAfterCreation *bool   `json:"explain_after_creation"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	fields := map[string]any{}
	for _, c := range []struct {
		name    string
		value   *string
		allowed []string
	}{
		{"theme", req.Theme, []string{"system", "light", "dark"}},
		{"font_size", req.FontSize, []string{"normal", "large"}},
		{"research_mode", req.ResearchMode, []string{"none", "concise", "deep"}},
	} {
		if c.value == nil {
			continue
		}
		if !slices.Contains(c.allowed, *c.value) {
			common.WriteError(w, http.StatusBadRequest, "Pilihan pengaturan tidak valid.")
			return
		}
		fields[c.name] = *c.value
	}
	if req.UserCallName != nil {
		name := strings.ReplaceAll(cleanText(*req.UserCallName), "\n", " ")
		if len([]rune(name)) > maxCallName {
			common.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Nama panggilan maksimal %d karakter.", maxCallName))
			return
		}
		fields["user_call_name"] = name
	}
	if req.CustomInstructions != nil {
		text := cleanText(*req.CustomInstructions)
		if len([]rune(text)) > maxInstructions {
			common.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Instruksi khusus maksimal %d karakter.", maxInstructions))
			return
		}
		fields["custom_instructions"] = text
	}
	if req.ExplainAfterCreation != nil {
		fields["explain_after_creation"] = *req.ExplainAfterCreation
	}
	if len(fields) == 0 {
		common.WriteError(w, http.StatusBadRequest, "Tidak ada pengaturan yang diubah.")
		return
	}
	saveAndReturn(w, r.Header.Get("X-Account-ID"), fields)
}

// ResetSettings mengembalikan satu bagian ke nilai bawaan.
func ResetSettings(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Section string `json:"section"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	d := database.DefaultSettings()
	switch req.Section {
	case "appearance":
		saveAndReturn(w, r.Header.Get("X-Account-ID"), map[string]any{"theme": d.Theme, "font_size": d.FontSize})
	case "ai":
		saveAndReturn(w, r.Header.Get("X-Account-ID"), map[string]any{
			"user_call_name": d.UserCallName, "custom_instructions": d.CustomInstructions,
			"research_mode": d.ResearchMode, "explain_after_creation": d.ExplainAfterCreation,
		})
	default:
		common.WriteError(w, http.StatusBadRequest, "Bagian pengaturan tidak valid.")
	}
}

func saveAndReturn(w http.ResponseWriter, accountID string, fields map[string]any) {
	if err := database.SaveSettings(accountID, fields); err != nil {
		settingsUnavailable(w, err)
		return
	}
	settings, _, err := database.GetSettings(accountID)
	if err != nil {
		settingsUnavailable(w, err)
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

// confirmPassword memeriksa password sebelum aksi sensitif. Percobaannya memakai batas yang sama
// dengan login. Password salah dibalas 403, bukan 401, supaya browser tidak mengira sesinya habis
// lalu mengirim ulang permintaan.
func confirmPassword(w http.ResponseWriter, accountID, password string) (types.Account, bool) {
	var account types.Account
	allowed, err := database.TakeLoginAttempt(accountID, loginMaxAttempts)
	if err != nil {
		settingsUnavailable(w, err)
		return account, false
	}
	if !allowed {
		common.WriteError(w, http.StatusTooManyRequests, "Terlalu banyak password salah. Coba lagi paling lama 1 jam lagi.")
		return account, false
	}
	var rows []struct {
		types.Account
		Password struct {
			Hashed string `json:"hashed_password"`
		} `json:"password"`
	}
	if err := database.SelectOne("account", "account_id", accountID, "account_id,username,email,password_id,password(hashed_password)", &rows); err != nil || len(rows) == 0 {
		settingsUnavailable(w, fmt.Errorf("akun tidak terbaca: %v", err))
		return account, false
	}
	if !checkPassword(rows[0].Password.Hashed, password) {
		common.WriteError(w, http.StatusForbidden, "Password salah.")
		return account, false
	}
	loginSucceeded(rows[0].Account)
	return rows[0].Account, true
}

// ChangePassword mengganti password dari halaman Settings. Sesi lain dimatikan dan
// browser ini mendapat sesi baru.
func ChangePassword(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	if len(req.New) < 8 || len(req.New) > 128 {
		common.WriteError(w, http.StatusBadRequest, "Password baru harus 8 sampai 128 karakter.")
		return
	}
	if req.New == req.Current {
		common.WriteError(w, http.StatusBadRequest, "Password baru harus berbeda dari password lama.")
		return
	}
	account, ok := confirmPassword(w, r.Header.Get("X-Account-ID"), req.Current)
	if !ok {
		return
	}
	hashed, err := hashPassword(req.New)
	if err == nil {
		err = database.UpdatePassword(account.AccountID, hashed)
	}
	if err != nil {
		settingsUnavailable(w, err)
		return
	}
	if err := session.IssueSession(w, account.AccountID, account.Username, account.Email); err != nil {
		common.WriteError(w, http.StatusServiceUnavailable, "Password sudah diganti. Muat ulang halaman lalu masuk lagi.")
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// DeleteAccount menghapus akun, semua proyek, dan data lainnya secara permanen.
func DeleteAccount(st *types.Store, w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		common.WriteError(w, http.StatusBadRequest, "Isi permintaan tidak valid.")
		return
	}
	account, ok := confirmPassword(w, r.Header.Get("X-Account-ID"), req.Password)
	if !ok {
		return
	}
	if err := database.DeleteAccount(account.AccountID, account.PasswordID); err != nil {
		fmt.Println("err (from SETTINGS delete account): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Akun gagal dihapus. Coba lagi.")
		return
	}
	st.Mu.Lock()
	st.Projects = slices.DeleteFunc(st.Projects, func(p types.Project) bool { return p.AccountID == account.AccountID })
	st.Mu.Unlock()
	session.ClearTokenCookie(w)
	session.ClearRefreshCookie(w)
	common.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
