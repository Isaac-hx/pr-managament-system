package logger

import (
	"log/slog"
	"os"
	"strings"
)

// InitLogger menginisialisasi structured logger bawaan Go (log/slog).
// Menggunakan JSON handler untuk production agar mudah di-parse oleh sistem log agregator (ELK, Loki, Datadog),
// atau Text handler untuk kenyamanan membaca di terminal development.
func InitLogger(env string) *slog.Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true, // Sertakan file & nomor baris untuk debugging yang efektif
	}

	if strings.ToLower(env) == "production" {
		opts.Level = slog.LevelInfo
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}
