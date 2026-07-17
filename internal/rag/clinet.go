package rag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	Url = "http://2.26.118.38:25833/ask"
)

type Massage struct {
	Question string `json:"question"`
}

func ConnectToRag() error {
	slog.Info("connect to rag")

	msg := Massage{
		Question: "Болит головушка",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		slog.Error("failed to json.Marshal", "error", err)
		return fmt.Errorf("failed to json.Marshal: %w", err)
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("POST", Url, bytes.NewReader(data))
	if err != nil {
		slog.Error("failed to http.NewRequest", "error", err)
		return fmt.Errorf("failed to http.NewRequest: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("failed to http.Post", "error", err, "status", resp.StatusCode)
		return fmt.Errorf("failed to http.Post: %w, status: %d", err, resp.StatusCode)
	}
	defer resp.Body.Close()

	slog.Debug("connect to rag success", "status", resp.StatusCode)
	return nil
}
