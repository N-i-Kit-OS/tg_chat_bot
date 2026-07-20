package variables

import "os"

var (
	Url      = "URL_RAG"
	ThinkMsg = "Думаю, пожалуйста, подождите..."
	BotToken = os.Getenv("BOT_TOKEN")
)
