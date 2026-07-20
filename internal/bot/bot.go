package bot

import (
	constans "chatbot_tg_med/internal"
	variables "chatbot_tg_med/internal"
	"fmt"
	"log/slog"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func CreateBot() (*tgbotapi.BotAPI, error) {
	slog.Debug("create bot")

	bot, err := tgbotapi.NewBotAPI(os.Getenv(variables.BotToken))
	if err != nil {
		slog.Error("failed to create bot", "error", err)
		return nil, fmt.Errorf("failed to create bot %w", err)
	}

	bot.Debug = true

	slog.Debug("bot created", "bot", bot.Self.UserName)
	return bot, nil
}

func GetQwestion(bot *tgbotapi.BotAPI) (string, int64, int, error) {
	slog.Debug("geting qwestion from user")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			slog.Debug("got message from user", "message", update.Message.Text)

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, constans.ThinkMsg)
			msg.ReplyToMessageID = update.Message.MessageID

			_, err := bot.Send(msg)
			if err != nil {
				slog.Error("failed to send message to user", "error", err, "messageID", update.Message.MessageID, "chatID", update.Message.Chat.ID)
				return "", 0, 0, fmt.Errorf("failed to send message to user: %w", err)
			}

			slog.Debug("message sent to user", "messageID", update.Message.MessageID, "chatID", update.Message.Chat.ID)
			return update.Message.Text, update.Message.Chat.ID, update.Message.MessageID, nil
		}
	}

	slog.Debug("no message from user")
	return "", 0, 0, nil
}

func SendAnswer(bot *tgbotapi.BotAPI, answ string, chatID int64, messageID int) error {
	slog.Debug("sending answer to user")

	msg := tgbotapi.NewMessage(chatID, answ)
	msg.ReplyToMessageID = messageID

	_, err := bot.Send(msg)
	if err != nil {
		slog.Error("failed to send message to user", "error", err, "messageID", messageID, "chatID", chatID)
		return fmt.Errorf("failed to send message to user: %w", err)
	}

	slog.Debug("message sent to user", "messageID", messageID, "chatID", chatID)
	return nil
}
