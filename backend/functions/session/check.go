package session

import (
	"fmt"
	"net/http"

	"ai-tool-builder/functions/common"
	"ai-tool-builder/functions/database"
	"ai-tool-builder/types"
)

// CheckSession mengembalikan status session berdasarkan token di cookie/header.
func CheckSession(st *types.Store, w http.ResponseWriter, r *http.Request) {
	raw, err := TokenFromRequest(r)
	has, pending := false, false
	if err != nil {
		fmt.Println("err: ", err)
	}
	if err == nil && raw != "" {
		id, _, _, purpose, _, ok, e := findToken(raw)
		if e != nil {
			fmt.Println("err: ", e)
		}
		if e == nil && ok {
			if verified, err := database.IsAccountVerified(id); err != nil {
				fmt.Println("err: ", err)
			} else {
				has = verified && purpose == "session"
				pending = !verified
			}
		}
	}
	common.WriteJSON(w, http.StatusOK, types.SessionResponse{HasSession: has, NeedsVerification: pending})
}
