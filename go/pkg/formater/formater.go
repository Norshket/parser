package formater

import (
	"context"
	"log"
	"time"

	"github.com/ollama/ollama/api"
)

func Format(prompt, text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	// 3. Формируем запрос
	stream := false
	req := &api.ChatRequest{
		Model: "qwen2.5:7b",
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
		Options: map[string]interface{}{
			"temperature": 0.1,
			"num_ctx":     4096,
		},
	}

	var responseContent string
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		responseContent += resp.Message.Content
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	return responseContent, nil
}
