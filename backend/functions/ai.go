package functions

import (
	"html"
	"regexp"
	"strings"

	"ai-tool-builder/types"
)

var (
	reQuestion   = regexp.MustCompile(`(?i)\?\s*$|^(apa|kenapa|bagaimana|apakah|jelaskan)\b`)
	reKalkulator = regexp.MustCompile(`(?i)kalkulator|hitung`)
	reTracker    = regexp.MustCompile(`(?i)tracker|catat|lacak`)
	reBug        = regexp.MustCompile(`(?i)bug`)
	reError      = regexp.MustCompile(`(?i)error`)
)

// IsQuestion memeriksa apakah pesan pengguna berupa pertanyaan.
func IsQuestion(text string) bool {
	return reQuestion.MatchString(strings.TrimSpace(text))
}

// PickTemplate memilih template dari kata kunci pesan.
func PickTemplate(text string) string {
	if reKalkulator.MatchString(text) {
		return "Kalkulator"
	}
	if reTracker.MatchString(text) {
		return "Tracker"
	}
	return "Website"
}

// TemplateCode membuat kode HTML untuk salah satu template tiruan.
func TemplateCode(kind, title string) string {
	t := html.EscapeString(title)
	style := `<style>body{font:16px system-ui;margin:0;padding:24px;color:#17171a}input,button{font:inherit;padding:8px 10px;margin:4px 0}button{background:#17171a;color:#fff;border:0;border-radius:8px}.c{max-width:420px;margin:auto}li{padding:6px 0;border-bottom:1px solid #eee}</style>`
	switch kind {
	case "Kalkulator":
		return style + `<div class=c><h2>` + t + `</h2><input id=a type=number placeholder="Angka pertama"><br><input id=b type=number placeholder="Angka kedua"><br><button onclick="r.textContent='Hasil: '+(+a.value + +b.value)">Hitung</button><p id=r></p></div>`
	case "Tracker":
		return style + `<div class=c><h2>` + t + `</h2><input id=i placeholder="Tambah item"> <button onclick="if(i.value){var e=document.createElement('li');e.textContent=i.value;l.appendChild(e);i.value=''}">Tambah</button><ul id=l></ul></div>`
	default:
		return style + `<div class=c><h1>` + t + `</h1><p>Halaman sederhana dari permintaanmu.</p><button>Mulai</button></div>`
	}
}

// MockReply membuat balasan AI tiruan. Jika pesan bukan pertanyaan, draft juga diisi.
// Pemanggil harus memegang st.Mu.
func MockReply(p *types.Project, prompt string) types.Message {
	if IsQuestion(prompt) {
		return types.Message{
			R: "a",
			T: "Itu pertanyaan, jadi saya hanya menjawab tanpa mengubah karya. Jika ingin saya membuat atau mengubah sesuatu, jelaskan hasil yang diinginkan.",
		}
	}

	kind := PickTemplate(prompt)
	code := TemplateCode(kind, p.Name)
	if reBug.MatchString(prompt) {
		code += `<script>undefinedFunction()<\/script>`
	}
	p.Draft = &types.Draft{
		HTML:   code,
		Prompt: prompt,
		Fail:   reError.MatchString(prompt),
	}

	label := "website sederhana"
	if kind != "Website" {
		label = strings.ToLower(kind)
	}
	text := "Saya pilih " + label + " untuk kebutuhan ini. Alternatifnya, bisa dibuat sebagai dashboard ringkas.\n\n" +
		"Hasil ini masih draft. Tekan Lakukan untuk menerapkannya.\n\n" +
		"Saya juga punya ide menambahkan ekspor ke tampilan cetak. Mau disimpan sebagai catatan, dikerjakan, atau diabaikan?"
	return types.Message{R: "a", T: text}
}
