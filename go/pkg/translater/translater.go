package translater

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
)

func Translate(prompt, text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	// 3. Формируем запрос
	stream := false
	req := &api.ChatRequest{
		Model: "translategemma:latest",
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
			"temperature": 0.1,  // Низкая температура для точности
			"num_ctx":     4096, // Достаточный контекст для длинных текстов
		},
	}

	// 4. Отправляем запрос
	var responseContent string
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		responseContent += resp.Message.Content
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// 5. Очистка ответа (если модель всё же добавила лишнее)
	responseContent = strings.TrimSpace(responseContent)

	// Иногда модели любят добавлять "Вот перевод:" или кавычки
	responseContent = strings.TrimPrefix(responseContent, "Вот перевод:")
	responseContent = strings.TrimPrefix(responseContent, "Перевод:")
	responseContent = strings.TrimSpace(responseContent)

	// Убираем случайные обрамляющие кавычки
	if strings.HasPrefix(responseContent, "«") && strings.HasSuffix(responseContent, "»") {
		responseContent = strings.TrimSuffix(strings.TrimPrefix(responseContent, "«"), "»")
	}

	return responseContent, nil
}
