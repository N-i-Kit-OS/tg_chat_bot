package rag

import (
	"bytes"
	variables "chatbot_tg_med/internal"
	"chatbot_tg_med/internal/structs"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func NewClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
	}
}

func GetAnswer(client *http.Client, msg structs.Massage) (string, error) {
	data, err := json.Marshal(msg)
	if err != nil {
		slog.Error("failed to json.Marshal", "error", err)
		return "", fmt.Errorf("failed to json.Marshal: %w", err)
	}

	req, err := http.NewRequest("POST", variables.Url, bytes.NewReader(data))
	if err != nil {
		slog.Error("failed to http.NewRequest", "error", err)
		return "", fmt.Errorf("failed to http.NewRequest: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("failed to http.Post", "error", err)
		return "", fmt.Errorf("failed to http.Post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("status code not 200", "status", resp.StatusCode)
		return "", fmt.Errorf("status code not 200: %w", err)
	}

	var answer structs.Answer
	decoder := json.NewDecoder(resp.Body)

	err = decoder.Decode(&answer)
	if err != nil {
		slog.Error("failed to decoder.Decode", "error", err)
		return "", fmt.Errorf("failed to decoder.Decode: %w", err)
	}

	slog.Debug("GetAnswer", "answer", answer.Answer)
	return answer.Answer, nil
}
