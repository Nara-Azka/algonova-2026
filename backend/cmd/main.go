package main

import (
	"flag"
	"log"
	"net/http"

	"ai-tool-builder/functions"
	"ai-tool-builder/types"
)

func main() {
	addr := flag.String("addr", ":8080", "alamat server")
	web := flag.String("web", "../frontend", "folder file frontend")
	data := flag.String("data", "data/store.json", "file penyimpanan data")
	flag.Parse()

	st := &types.Store{Path: *data}
	if err := functions.LoadStore(st); err != nil {
		log.Fatalf("gagal memuat data: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/projects", bind(st, functions.ListProjects))
	mux.HandleFunc("POST /api/projects", bind(st, functions.CreateProject))
	mux.HandleFunc("GET /api/projects/{id}", bind(st, functions.GetProject))
	mux.HandleFunc("PATCH /api/projects/{id}/title", bind(st, functions.RenameTitle))
	mux.HandleFunc("DELETE /api/projects/{id}", bind(st, functions.DeleteProject))
	mux.HandleFunc("POST /api/projects/{id}/messages", bind(st, functions.SendMessage))
	mux.HandleFunc("POST /api/projects/{id}/stop", bind(st, functions.StopMessage))
	mux.HandleFunc("POST /api/projects/{id}/apply", bind(st, functions.ApplyDraft))
	mux.HandleFunc("POST /api/projects/{id}/discard-draft", bind(st, functions.DiscardDraft))
	mux.HandleFunc("POST /api/projects/{id}/layout", bind(st, functions.SaveLayout))
	mux.HandleFunc("POST /api/projects/{id}/preview-error", bind(st, functions.ReportPreviewError))
	mux.HandleFunc("POST /api/projects/{id}/save", bind(st, functions.SaveProject))
	mux.Handle("GET /", http.FileServer(http.Dir(*web)))

	log.Printf("WijakStudio berjalan di http://localhost%s (frontend: %s, data: %s)", *addr, *web, *data)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// bind menyambungkan store ke handler API.
func bind(st *types.Store, h func(*types.Store, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h(st, w, r)
	}
}
