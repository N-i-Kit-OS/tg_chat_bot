package app

import (
	"chatbot_tg_med/internal/bot"
	"chatbot_tg_med/internal/rag"
	"chatbot_tg_med/internal/structs"
	"fmt"
	"log/slog"
)

func Run() error {
	slog.Debug("Starting telegram bot")

	ragClient := rag.NewClient()
	tgbot, err := bot.CreateBot()
	if err != nil {
		return fmt.Errorf("failed to create bot: %w", err)
	}

	msg, chatID, messageID, err := bot.GetQwestion(tgbot)
	if err != nil {
		return fmt.Errorf("failed to get qwestion: %w", err)
	}

	answ, err := rag.GetAnswer(ragClient, structs.Massage{Question: msg})
	if err != nil {
		return fmt.Errorf("failed to get answer: %w", err)
	}

	err = bot.SendAnswer(tgbot, answ, chatID, messageID)
	if err != nil {
		return fmt.Errorf("failed to send answer: %w", err)
	}

	return nil
}
