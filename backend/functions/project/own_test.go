package project

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-tool-builder/types"
)

func TestOwner(t *testing.T) {
	id := NewProjectID()
	st := &types.Store{Projects: []types.Project{NewProject("budi", id, "x")}}
	for _, who := range []string{"budi", "ani"} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.SetPathValue("id", id)
		r.Header.Set("X-Account-ID", who)
		w := httptest.NewRecorder()
		GetProject(st, w, r)
		t.Log(who, w.Code)
		if (who == "budi") != (w.Code == 200) {
			t.Fail()
		}
	}
}
