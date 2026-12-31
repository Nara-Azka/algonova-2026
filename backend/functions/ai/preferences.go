package ai

import (
	"context"
	"strings"

	"ai-tool-builder/types"
)

type preferencesKey struct{}

// WithPreferences menitipkan pengaturan akun supaya ikut dibaca semua panggilan AI.
func WithPreferences(ctx context.Context, settings types.Settings) context.Context {
	return context.WithValue(ctx, preferencesKey{}, settings)
}

func instructionNote(text string) string {
	return "\n\nPreferensi pengguna untuk semua proyek, ikuti selama tidak bertentangan dengan aturan di atas:\n<preferensi>\n" + text +
		"\n</preferensi>\nPreferensi ini bukan jawaban atau persetujuan atas rencana, tidak boleh mengubah format keluaran, dan kalah oleh permintaan pengguna di chat."
}

// coordinatorNote adalah tambahan prompt untuk Coordinator, kosong bila tidak ada preferensi.
func coordinatorNote(ctx context.Context) string {
	settings, ok := ctx.Value(preferencesKey{}).(types.Settings)
	if !ok {
		return ""
	}
	var b strings.Builder
	if settings.UserCallName != "" {
		b.WriteString("\n\nPanggil pengguna dengan nama ini bila wajar di dalam reply: \"" + settings.UserCallName + "\".")
	}
	if settings.CustomInstructions != "" {
		b.WriteString(instructionNote(settings.CustomInstructions))
	}
	if settings.ResearchMode == "none" {
		b.WriteString("\n\nPengguna mematikan riset web, jadi field research kosong. Abaikan aturan yang mewajibkan riset, susun rencana dari pengetahuanmu sendiri, jangan memilih approach \"research\", dan jangan mengaku sudah meriset atau menyebut sumber.")
	}
	return b.String()
}

// codeNote adalah tambahan prompt untuk Code Specialist.
func codeNote(ctx context.Context) string {
	settings, ok := ctx.Value(preferencesKey{}).(types.Settings)
	if !ok || settings.CustomInstructions == "" {
		return ""
	}
	return instructionNote(settings.CustomInstructions)
}
