package session

import (
	"fmt"
	"net/http"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/types"
)

// RefreshSession mematikan token lama lalu membuat sesi login dan refresh token baru.
func RefreshSession(st *types.Store, w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie("refresh_token")
	if err != nil || refreshCookie.Value == "" {
		common.WriteError(w, http.StatusUnauthorized, "Token tidak valid atau sudah kadaluwarsa.")
		return
	}
	accountID, username, tokenType, purpose, _, ok, err := findToken(refreshCookie.Value)
	if err != nil {
		fmt.Println("err (from REFRESH token lookup): ", err)
		common.WriteError(w, http.StatusServiceUnavailable, "Validasi refresh token gagal. Coba lagi.")
		return
	}
	if !ok || tokenType != "refresh" || purpose != "refresh" {
		ClearTokenCookie(w)
		ClearRefreshCookie(w)
		common.WriteError(w, http.StatusUnauthorized, "Token tidak valid atau sudah kadaluwarsa.")
		return
	}

	if verified, err := database.IsAccountVerified(accountID); err != nil || !verified {
		common.WriteError(w, http.StatusForbidden, "Email belum diverifikasi.")
		return
	}

	claims, _, _, _ := parseJWT(refreshCookie.Value)
	if err := IssueSession(w, accountID, username, claims.Email); err != nil {
		fmt.Println("err: ", err)
		ClearTokenCookie(w)
		common.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui sesi: "+err.Error())
		return
	}
	common.WriteJSON(w, http.StatusOK, types.VerifyResponse{
		OK:      true,
		Message: "Sesi diperbarui.",
	})
}
