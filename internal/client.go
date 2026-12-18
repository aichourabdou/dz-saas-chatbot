package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Message string        `json:"message"`
	History []chatMessage `json:"history"`
	Model   string        `json:"model"`
}

type chatResponse struct {
	Reply string `json:"reply"`
	Error string `json:"error"`
}

func (a *App) chat(message string, history []chatMessage, model string) (string, error) {
	payload, err := json.Marshal(chatRequest{Message: message, History: history, Model: model})
	if err != nil {
		return "", err
	}

	cmd := exec.Command("python3", "src/chat.py")
	cmd.Stdin = bytes.NewReader(payload)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("python chat: %w: %s", err, stderr.String())
	}

	var result chatResponse
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return "", fmt.Errorf("decode reply: %w", err)
	}
	if result.Error != "" {
		return "", fmt.Errorf("python chat: %s", result.Error)
	}
	if result.Reply == "" {
		return "", fmt.Errorf("python chat: empty reply")
	}

	return result.Reply, nil
}
