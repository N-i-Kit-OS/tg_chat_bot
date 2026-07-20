package main

import (
	"chatbot_tg_med/internal/app"
	"log/slog"
	"os"
)

func main() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	slog.Info("chat bot started")

	for {
		err := app.Run()
		if err != nil {
			slog.Error("failed to running bot", "error", err)
			os.Exit(1)
		}

		slog.Debug("iteration completed")
	}
}
