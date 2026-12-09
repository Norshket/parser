package product_inner_table

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/sirupsen/logrus"
)

type ProductTableTranslateDeps struct {
	ProductInnerTableRepository *ProductInnerTableRepository
}

type ProductTableTranslate struct {
	ProductInnerTableRepository *ProductInnerTableRepository
}

func NewProductTableTranslate(deps ProductTableTranslateDeps) *ProductTableTranslate {
	return &ProductTableTranslate{
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
	}
}

func (pt *ProductTableTranslate) Translate() {

	tables, err := pt.ProductInnerTableRepository.GetNotTranslatedRecords()
	if err != nil {
		logrus.Error(err)
		return
	}

	for _, table := range tables {

		text, err := translateWithOllama(table.Value)

		if err != nil {
			logrus.Error(err)
			return
		}

		table.TranslateValue = &text
		table.IsTranslated = true

		pt.ProductInnerTableRepository.Update(&table)
	}
}

func translateWithOllama(text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	systemPrompt := `Translate the text content inside the HTML table into Russian without modifying any HTML tags, their attributes (including title), or the overall table structure.

Only translate the text inside <th> and <td> elements. Preserve all HTML tags, whitespace, indentation, and line breaks exactly as in the original code.

If you need to translate only the values and keep headers in English, use this additional instruction: "Translate only the text inside <td> elements, leave the content of <th> unchanged."

Do not add any comments, explanations, or extra text — output only the final HTML code with translated content.`

	stream := false
	req := &api.ChatRequest{
		Model: "translategemma:latest",
		Messages: []api.Message{
			{
				Role:    "system",
				Content: systemPrompt,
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

	responseContent = strings.TrimSpace(responseContent)

	responseContent = strings.TrimPrefix(responseContent, "Вот перевод:")
	responseContent = strings.TrimPrefix(responseContent, "Перевод:")
	responseContent = strings.TrimSpace(responseContent)

	if strings.HasPrefix(responseContent, "«") && strings.HasSuffix(responseContent, "»") {
		responseContent = strings.TrimSuffix(strings.TrimPrefix(responseContent, "«"), "»")
	}
	return responseContent, nil
}
