package common

import (
	"os"
)

// GetEnv mengembalikan nilai env untuk key tertentu.
// Env sudah dimuat sekali di main.go lewat godotenv.Load.
func GetEnv(key string) string {
	return os.Getenv(key)
}
