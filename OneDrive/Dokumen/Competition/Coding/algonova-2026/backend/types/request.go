package types

// MessageRequest adalah isi permintaan kirim pesan chat.
type MessageRequest struct {
	Text string `json:"text"`
}

// TitleRequest adalah isi permintaan ganti judul Chat atau Hasil.
type TitleRequest struct {
	Section string `json:"section"`
	Value   string `json:"value"`
}

// PreviewErrorRequest adalah laporan error dari skrip GUARD di Preview.
type PreviewErrorRequest struct {
	Message string `json:"message"`
	Line    int    `json:"line"`
}
