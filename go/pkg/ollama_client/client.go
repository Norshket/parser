package ollama_client

import (
	"context"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
)

type OllamaClientDeps struct {
	Model   string
	Timeout time.Duration
}
type OllamaClient struct {
	Model   string
	Timeout time.Duration
}

func NewOllamaClient(deps OllamaClientDeps) *OllamaClient {
	return &OllamaClient{
		Model:   deps.Model,
		Timeout: deps.Timeout,
	}
}

func (llm *OllamaClient) Format(prompt, text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	var response string
	req := llm.getRequest(prompt, text)
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		response += resp.Message.Content
		return nil
	})

	return response, err
}

func (llm *OllamaClient) Translate(prompt, text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	var response string
	req := llm.getRequest(prompt, text)
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		response += resp.Message.Content
		return nil
	})
	if err != nil {
		return "", err
	}

	response = strings.TrimSpace(response)
	response = strings.TrimPrefix(response, "Вот перевод:")
	response = strings.TrimPrefix(response, "Перевод:")
	response = strings.TrimSpace(response)

	if strings.HasPrefix(response, "«") && strings.HasSuffix(response, "»") {
		response = strings.TrimSuffix(strings.TrimPrefix(response, "«"), "»")
	}

	return response, err
}

func (llm *OllamaClient) getRequest(prompt, text string) *api.ChatRequest {
	stream := false
	return &api.ChatRequest{
		Model: llm.Model,
		Messages: []api.Message{
			{
				Role:    "system",
				Content: prompt,
			},
			{
				Role:    "user",
				Content: text,
			},
		},
		Stream: &stream,
		Options: map[string]any{
			"temperature": 0.1,
			"num_ctx":     4096,
		},
	}
}
