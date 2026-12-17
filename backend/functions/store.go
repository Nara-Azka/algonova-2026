package functions

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"ai-tool-builder/types"
)

// NewProject membuat proyek baru dengan daftar kosong yang siap dipakai.
func NewProject(id int, name string) types.Project {
	return types.Project{
		ID:    id,
		Name:  name,
		Msgs:  []types.Message{},
		Draft: nil,
		Code:  nil,
		Ver:   []types.Version{},
		Log:   []string{},
		Fresh: true,
		Key:   0,
	}
}

// SeedStore mengisi data awal tiruan: "Karya baru" dan "Kalkulator tagihan".
func SeedStore(st *types.Store) {
	p1 := NewProject(1, "Karya baru")

	p2 := NewProject(2, "Kalkulator tagihan")
	p2.Fresh = false
	code := TemplateCode("Kalkulator", "Kalkulator tagihan")
	p2.Code = &code
	p2.Msgs = []types.Message{
		{R: "u", T: "Buat kalkulator tagihan"},
		{R: "a", T: "Kalkulator sudah diterapkan."},
	}
	p2.Ver = []types.Version{
		{N: 1, Time: "14 Des 2026, 09.10", Sum: "Buat kalkulator tagihan"},
	}
	p2.Log = []string{"[sistem] Versi 1 diterapkan"}

	st.NextID = 2
	st.Projects = []types.Project{p1, p2}
}

// LoadStore membaca file data. Jika file belum ada, data awal tiruan dibuat lalu disimpan.
func LoadStore(st *types.Store) error {
	raw, err := os.ReadFile(st.Path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		SeedStore(st)
		st.Mu.Lock()
		defer st.Mu.Unlock()
		return SaveStore(st)
	}

	var disk types.DiskStore
	if err := json.Unmarshal(raw, &disk); err != nil {
		return err
	}
	st.NextID = disk.NextID
	st.Projects = disk.Projects
	for i := range st.Projects {
		p := &st.Projects[i]
		if p.Msgs == nil {
			p.Msgs = []types.Message{}
		}
		if p.Ver == nil {
			p.Ver = []types.Version{}
		}
		if p.Log == nil {
			p.Log = []string{}
		}
	}
	return nil
}

// SaveStore menulis data ke file JSON dengan aman (tulis file sementara lalu ganti nama).
// Pemanggil harus memegang st.Mu.
func SaveStore(st *types.Store) error {
	dir := filepath.Dir(st.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	disk := types.DiskStore{NextID: st.NextID, Projects: st.Projects}
	raw, err := json.MarshalIndent(disk, "", "    ")
	if err != nil {
		return err
	}
	tmp := st.Path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, st.Path)
}

// FindProject mencari proyek berdasarkan id. Pemanggil harus memegang st.Mu.
func FindProject(st *types.Store, id int) *types.Project {
	for i := range st.Projects {
		if st.Projects[i].ID == id {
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
