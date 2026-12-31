package types

// RegisterRequest adalah isi permintaan buat akun.
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest adalah isi permintaan masuk.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// VerifyRequest adalah isi permintaan verifikasi kontak.
type VerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// RegisterResponse adalah balasan buat akun.
type RegisterResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// VerifyResponse adalah balasan verifikasi kontak.
type VerifyResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// Account adalah satu baris tabel account di Supabase.
type Account struct {
	AccountID        string `json:"account_id"`
	Username         string `json:"username"`
	HashedPassword   string `json:"hashed_password"`
	Email            string `json:"email"`
	FailedLoginCount int    `json:"failed_login_count"`
	LoginFailedSince string `json:"login_failed_since"`
	PasswordID       string `json:"password_id"`
	CreatedAt        string `json:"created_at"`
}

// TokenRecord adalah satu baris tabel token di Supabase.
type TokenRecord struct {
	TokenID      string `json:"token_id"`
	AccountID    string `json:"account_id"`
	TokenType    string `json:"token_type"`
	TokenHash    string `json:"token_hash"`
	CreatedAt    string `json:"created_at"`
	ExpiredAt    string `json:"expired_at"`
	IsNowExpired bool   `json:"is_now_expired"`
}
