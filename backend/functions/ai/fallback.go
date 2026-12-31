package ai

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"
)

// ErrBusy: model utama dan semua cadangan menjawab 503.
var ErrBusy = errors.New("semua model sibuk (503)")

// BusyMessage mengganti pesan galat bila penyebabnya ErrBusy. role: nama peran AI.
func BusyMessage(err error, role, otherwise string) string {
	if errors.Is(err, ErrBusy) {
		return "Model dari AI " + role + " mengalami terlalu banyak permintaan. Coba lagi dilain waktu"
	}
	return otherwise
}

// Batas waktu satu model, supaya model yang menggantung tidak menahan cadangannya.
var modelTimeout = 90 * time.Second

// modelChain: model utama, lalu cadangan dari env (dipisah koma), tanpa duplikat.
func modelChain(primary, fallbackEnv string) []string {
	var chain []string
	seen := map[string]bool{}
	for _, m := range append([]string{primary}, strings.Split(os.Getenv(fallbackEnv), ",")...) {
		if m = strings.TrimSpace(m); m != "" && !seen[m] {
			seen[m] = true
			chain = append(chain, m)
		}
	}
	return chain
}

// canFallback: limit, server error, model tidak ada, waktu habis, jaringan, atau
// balasan kosong. Permintaan atau API key yang salah tidak diulang.
func canFallback(err error) bool {
	var apiErr genai.APIError
	if !errors.As(err, &apiErr) {
		return true
	}
	return apiErr.Code == 404 || apiErr.Code == 408 || apiErr.Code == 429 || apiErr.Code >= 500
}

// completeWithFallback mencoba tiap model berurutan sampai ada yang berhasil.
func completeWithFallback(ctx context.Context, primary, fallbackEnv, key, systemPrompt, userPrompt string, jsonMode bool) (string, error) {
	if key == "" {
		return "", fmt.Errorf("kunci API Gemini belum diisi")
	}
	var lastErr error
	allBusy := true
	for i, model := range modelChain(primary, fallbackEnv) {
		tryCtx, cancel := context.WithTimeout(ctx, modelTimeout)
		text, err := completeGenAI(tryCtx, model, key, systemPrompt, userPrompt, jsonMode)
		cancel()
		if err == nil {
			if i > 0 {
				fmt.Println("AI memakai model cadangan: ", model)
			}
			return text, nil
		}
		fmt.Println("err (from MODEL "+model+"): ", err)
		lastErr = err
		var apiErr genai.APIError
		allBusy = allBusy && errors.As(err, &apiErr) && apiErr.Code == 503
		// ctx utama batal berarti pengguna menekan Stop.
		if ctx.Err() != nil || !canFallback(err) {
			return "", err
		}
	}
	if lastErr == nil {
		return "", fmt.Errorf("model Gemini belum diisi")
	}
	if allBusy {
		return "", fmt.Errorf("%w: %w", ErrBusy, lastErr)
	}
	return "", lastErr
}
