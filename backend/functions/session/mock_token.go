package session

import (
	"time"
)

// mockHasSession mengontrol nilai balasan percobaan check_session.
// Ubah ke true untuk mensimulasikan token ada, atau false untuk token tidak ada.
var mockHasSession = false

// HasSession mengembalikan nilai mock untuk percobaan check_session.
func HasSession() bool {
	return mockHasSession
}

// mockTokenStore adalah daftar token percobaan untuk prototipe session.
var mockTokenStore = map[string]mockTokenEntry{
	"valid-token":   {Token: "valid-token", ExpiresAt: time.Now().Add(1 * time.Hour)},
	"expired-token": {Token: "expired-token", ExpiresAt: time.Now().Add(-1 * time.Hour)},
	"refresh-token": {Token: "refresh-token", ExpiresAt: time.Now().Add(-1 * time.Hour)},
}

// mockTokenEntry adalah record satu token percobaan.
type mockTokenEntry struct {
	Token     string
	ExpiresAt time.Time
	IsRefresh bool
}

// ValidateToken mengecek apakah token masih valid.
// Untuk prototipe ini, token "valid-token" selalu valid dan token lain dianggap tidak valid.
func ValidateToken(token string) (entry mockTokenEntry, ok bool) {
	entry, ok = mockTokenStore[token]
	if !ok {
		return
	}
	if entry.ExpiresAt.Before(time.Now()) {
		return mockTokenEntry{}, false
	}
	return entry, true
}

// RefreshToken mencoba membuat token baru dari token refresh.
// Untuk prototipe ini, hanya token "refresh-token" yang boleh di-refresh.
func RefreshToken(token string) (newToken string, newEntry mockTokenEntry, ok bool) {
	entry, valid := ValidateToken(token)
	if !valid || !entry.IsRefresh {
		return
	}
	newToken = token + "-refreshed"
	newEntry = mockTokenEntry{
		Token:     newToken,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsRefresh: false,
	}
	mockTokenStore[newToken] = newEntry
	return newToken, newEntry, true
}
