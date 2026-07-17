package main

import (
	"chatbot_tg_med/internal/rag"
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

	err := rag.ConnectToRag()
	if err != nil {
		slog.Error("failed to ConnectToRag", "error", err)
		os.Exit(1)
	}

	slog.Info("chat bot finished")
}
