package project

import (
	"crypto/rand"
	"fmt"
	"time"

	"ai-tool-builder/types"
)

// NewProjectID membuat UUID v4 acak.
func NewProjectID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// NewProject membuat proyek baru milik accountID.
func NewProject(accountID, id, name string) types.Project {
	return types.Project{
		ID:        id,
		AccountID: accountID,
		Name:      name,
		Msgs:      []types.Chat{},
		Ver:       []types.Version{},
		Log:       []string{},
		Fresh:     true,
	}
}

// FindProject mencari proyek berdasarkan id DAN pemiliknya. Pemanggil harus memegang st.Mu.
func FindProject(st *types.Store, id, accountID string) *types.Project {
	for i := range st.Projects {
		if st.Projects[i].ID == id && st.Projects[i].AccountID == accountID {
			return &st.Projects[i]
		}
	}
	return nil
}

// AddLog menambah satu baris log dengan jam sekarang. Pemanggil harus memegang st.Mu.
func AddLog(p *types.Project, text string) {
	p.Log = append(p.Log, "["+time.Now().Format("15:04:05")+"] "+text)
}

// FormatVersionTime mengubah waktu menjadi teks seperti "14 Des 2026, 09.10".
func FormatVersionTime(t time.Time) string {
	bulan := [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return t.Format("02") + " " + bulan[t.Month()-1] + " " + t.Format("2006, 15.04")
}
