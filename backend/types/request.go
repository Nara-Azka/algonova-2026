package types

// ChatRequest adalah isi permintaan kirim chat.
type ChatRequest struct {
	Text string `json:"text"`
}

// ProjectSetupRequest menyimpan judul tampilan dan slug sebelum chat pertama.
type ProjectSetupRequest struct {
	Title       string `json:"title"`
	ProjectName string `json:"project_name"`
}

// TitleRequest adalah isi permintaan ganti judul Chat atau Hasil.
type TitleRequest struct {
	Section string `json:"section"`
	Value   string `json:"value"`
}

// PreviewErrorRequest adalah laporan error dari skrip GUARD di Preview.
type PreviewErrorRequest struct {
	Massage string `json:"massage"`
	Line    int    `json:"line"`
}

// RestoreRequest meminta pemulihan kode dari versi tertentu.
type RestoreRequest struct {
	Version int `json:"version"`
}
