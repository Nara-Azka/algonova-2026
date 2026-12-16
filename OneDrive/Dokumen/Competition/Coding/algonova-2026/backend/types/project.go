package types

import "sync"

// Message adalah satu pesan di riwayat chat. R = "u" (pengguna), "a" (AI), atau "c" (catatan).
type Message struct {
	R string `json:"r"`
	T string `json:"t"`
}

// Draft adalah kode hasil AI yang menunggu tombol "Lakukan".
type Draft struct {
	HTML   string `json:"html"`
	Prompt string `json:"prompt"`
	Fail   bool   `json:"fail,omitempty"`
	Tried  bool   `json:"tried,omitempty"`
}

// Version adalah satu catatan versi yang sudah diterapkan.
type Version struct {
	N    int    `json:"n"`
	Time string `json:"time"`
	Sum  string `json:"sum"`
}

// Project adalah satu proyek beserta data yang disimpan.
type Project struct {
	ID    int       `json:"id"`
	Name  string    `json:"name"`
	Ct    string    `json:"ct,omitempty"`
	Rt    string    `json:"rt,omitempty"`
	Msgs  []Message `json:"msgs"`
	Draft *Draft    `json:"draft"`
	Code  *string   `json:"code"`
	Ver   []Version `json:"ver"`
	Log   []string  `json:"log"`
	Fresh bool      `json:"fresh"`
	Key   int       `json:"key"`
}

// Store adalah data di memori yang dipakai server. Path adalah lokasi file JSON.
type Store struct {
	Mu       sync.Mutex
	Path     string
	NextID   int
	Projects []Project
}

// DiskStore adalah bentuk data yang ditulis ke file JSON.
type DiskStore struct {
	NextID   int       `json:"nextId"`
	Projects []Project `json:"projects"`
}
