package common

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var projectNamePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidateProjectName(value string) (string, string) {
	clean := strings.TrimSpace(value)
	if len(clean) <= len("project-") || len(clean) > 50 || !strings.HasPrefix(clean, "project-") || !projectNamePattern.MatchString(clean) {
		return "", "project-name harus diawali project- lalu memakai huruf kecil, angka, dan tanda hubung (contoh: project-anto)."
	}
	return clean, ""
}

// ValidateSection memeriksa bagian sidebar: "chat" atau "res".
func ValidateSection(section string) bool {
	return section == "chat" || section == "res" || section == "project"
}

// ValidateTitle memeriksa judul Chat/Hasil: tidak kosong dan maksimal 50 karakter.
// Mengembalikan judul yang sudah dipangkas dan pesan kesalahan (kosong jika valid).
func ValidateTitle(value string) (string, string) {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return "", "Judul tidak boleh kosong."
	}
	n := utf8.RuneCountInString(clean)
	if n > 50 {
		return "", "Judul maksimal 50 karakter (sekarang " + Itoa(n) + ")."
	}
	return clean, ""
}

// ValidateChat memeriksa chat: tidak kosong dan maksimal 4000 karakter.
func ValidateChat(value string) (string, string) {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return "", "Pesan tidak boleh kosong."
	}
	if utf8.RuneCountInString(clean) > 4000 {
		return "", "Pesan maksimal 4000 karakter."
	}
	return clean, ""
}

// ValidateCode memeriksa kode Preview sebelum diterapkan.
func ValidateCode(html string) string {
	clean := strings.TrimSpace(html)
	if clean == "" {
		return "kode kosong."
	}
	if len(clean) > 200000 {
		return "kode melebihi batas 200.000 byte."
	}
	if !strings.Contains(clean, "<") || !strings.Contains(clean, ">") {
		return "kode harus berisi tag HTML."
	}
	return ""
}

// ShortName memotong pesan pertama menjadi nama proyek, maksimal 28 karakter.
func ShortName(value string) string {
	clean := strings.TrimSpace(value)
	if utf8.RuneCountInString(clean) <= 28 {
		return clean
	}
	runes := []rune(clean)
	return string(runes[:28])
}

// itoa mengubah angka kecil menjadi teks tanpa impor tambahan.
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}
