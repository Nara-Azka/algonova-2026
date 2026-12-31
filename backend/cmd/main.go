package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"ai-tool-builder/functions/account"
	"ai-tool-builder/functions/chat"
	"ai-tool-builder/functions/otp"
	"ai-tool-builder/functions/project"
	"ai-tool-builder/functions/session"
	"ai-tool-builder/types"
	"github.com/joho/godotenv"
)

func main() {
	// Muat .env dari beberapa lokasi agar tidak bergantung pada cwd.
	loaded := false
	for _, p := range []string{"../.env", ".env", "backend/.env", "../../backend/.env"} {
		if err := godotenv.Load(p); err == nil {
			loaded = true
			break
		}
	}
	if !loaded {
		fmt.Println("peringatan: file .env tidak ditemukan")
	}
	if os.Getenv("GEMINI_API_KEY") == "" {
		fmt.Println("peringatan: GEMINI_API_KEY kosong; coordinator/Code Specialist perlu API key dan model masing-masing")
	}

	addr := flag.String("addr", ":8080", "alamat server")
	web := flag.String("web", "../../frontend", "folder file frontend")
	flag.Parse()

	// Data proyek hanya di memori dan kosong lagi setiap server di-restart.
	st := &types.Store{}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/projects", session.WithSession(bind(st, project.ListProjects)))
	mux.HandleFunc("POST /api/projects", session.WithSession(bind(st, project.CreateProject)))
	mux.HandleFunc("POST /api/projects/{id}/setup", session.WithSession(bind(st, project.SetupProject)))
	mux.HandleFunc("GET /api/projects/{id}", session.WithSession(bind(st, project.GetProject)))
	mux.HandleFunc("GET /api/projects/{id}/process", session.WithSession(bind(st, chat.GetProjectProcess)))
	mux.HandleFunc("GET /api/projects/{id}/result", session.WithSession(bind(st, project.GetProjectResult)))
	mux.HandleFunc("PATCH /api/projects/{id}/title", session.WithSession(bind(st, project.RenameTitle)))
	mux.HandleFunc("DELETE /api/projects/{id}", session.WithSession(bind(st, project.DeleteProject)))
	mux.HandleFunc("POST /api/projects/{id}/chat", session.WithSession(bind(st, chat.SendChat)))
	mux.HandleFunc("POST /api/projects/{id}/approve-plan", session.WithSession(bind(st, chat.ApprovePlan)))
	mux.HandleFunc("POST /api/projects/{id}/stop", session.WithSession(bind(st, chat.StopChat)))
	mux.HandleFunc("POST /api/projects/{id}/apply", session.WithSession(bind(st, project.ApplyDraft)))
	mux.HandleFunc("POST /api/projects/{id}/restore", session.WithSession(bind(st, project.RestoreVersion)))
	mux.HandleFunc("POST /api/projects/{id}/discard-draft", session.WithSession(bind(st, project.DiscardDraft)))
	mux.HandleFunc("GET /api/projects/{id}/versions/{n}", session.WithSession(bind(st, project.GetVersionCode)))
	mux.HandleFunc("POST /api/projects/{id}/preview-error", session.WithSession(bind(st, project.ReportPreviewError)))
	mux.HandleFunc("POST /api/projects/{id}/save", session.WithSession(bind(st, project.SaveProject)))
	mux.HandleFunc("POST /api/register", bind(st, account.RegisterAccount))
	mux.HandleFunc("GET /api/otp/status", account.ForOTP(account.ResetOTPStatus, session.WithPurpose("pending", bind(st, otp.OTPStatus))))
	mux.HandleFunc("POST /api/otp/verify", account.ForOTP(account.ResetOTPVerify, session.WithPurpose("pending", bind(st, otp.OTPVerify))))
	mux.HandleFunc("POST /api/otp/resend", account.ForOTP(account.ResetOTPResend, session.WithPurpose("pending", bind(st, otp.OTPResend))))
	mux.HandleFunc("POST /api/password/forgot", bind(st, account.ForgotPassword))
	mux.HandleFunc("GET /api/password/reset", bind(st, account.ResetStatus))
	mux.HandleFunc("POST /api/password/reset", bind(st, account.ResetPassword))
	mux.HandleFunc("POST /api/login", bind(st, account.LoginAccount))
	mux.HandleFunc("GET /api/check_session", bind(st, session.CheckSession))
	mux.HandleFunc("GET /api/settings", session.WithSession(bind(st, account.GetSettings)))
	mux.HandleFunc("PATCH /api/settings", session.WithSession(bind(st, account.UpdateSettings)))
	mux.HandleFunc("POST /api/settings/reset", session.WithSession(bind(st, account.ResetSettings)))
	mux.HandleFunc("POST /api/account/password", session.WithSession(bind(st, account.ChangePassword)))
	mux.HandleFunc("POST /api/account/delete", session.WithSession(bind(st, account.DeleteAccount)))
	mux.HandleFunc("POST /api/logout", session.WithSession(account.Logout))
	mux.HandleFunc("POST /api/refresh", bind(st, session.RefreshSession))
	files := freshFiles(http.FileServer(http.Dir(*web)))
	mux.Handle("/", files)
	mux.Handle("/frontend/", http.StripPrefix("/frontend", files))
	mux.Handle("/authentication/{$}", http.RedirectHandler("/authentication/login/", http.StatusFound))

	log.Printf("WijakStudio berjalan di http://localhost%s (frontend: %s)", *addr, *web)
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// freshFiles meminta browser selalu memeriksa versi terbaru, supaya perubahan frontend
// langsung terlihat. File yang tidak berubah tetap tidak diunduh ulang (balasan 304).
func freshFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// bind menyambungkan store ke handler API dan membungkus middleware yang diinginkan.
func bind(st *types.Store, h func(*types.Store, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h(st, w, r)
	}
}

// withStore membungkus handler biasa ke bentuk http.HandlerFunc yang menerima store.
func withStore(st *types.Store, h func(*types.Store, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h(st, w, r)
	}
}
