package account

import (
	"fmt"
	"net/http"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/functions/session"
)

// Logout menonaktifkan semua token akun lalu menghapus cookie sesi.
func Logout(w http.ResponseWriter, r *http.Request) {
	if err := database.DeactivateTokens(r.Header.Get("X-Account-ID")); err != nil {
		fmt.Println("err (logout): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Log-out gagal. Coba lagi.")
		return
	}
	session.ClearTokenCookie(w)
	session.ClearRefreshCookie(w)
	common.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
