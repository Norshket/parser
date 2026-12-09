package product

import (
	"context"
	"fmt"
	"log"
	"parser/configs"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"regexp"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/sirupsen/logrus"
)

type ProductTransalterDeps struct {
	ProductRepository        *ProductRepository
	ProductInnerTableService *product_inner_table.ProductInnerTableService
	ProductImageService      *product_image.ProductImageService
	Config                   *configs.Config
}

type ProductTransalter struct {
	ProductRepository        *ProductRepository
	ProductInnerTableService *product_inner_table.ProductInnerTableService
	ProductImageService      *product_image.ProductImageService
	Config                   *configs.Config
}

func NewProductTransalter(deps ProductTransalterDeps) *ProductTransalter {
	return &ProductTransalter{
		ProductRepository:        deps.ProductRepository,
		ProductInnerTableService: deps.ProductInnerTableService,
		ProductImageService:      deps.ProductImageService,
		Config:                   deps.Config}
}

func (pt *ProductTransalter) Translate() {

	products, err := pt.ProductRepository.GetNotTranslatedRecords()
	if err != nil {
		logrus.Error(err)
		return
	}

	for _, product := range products {

		maskedtext, maskedMap := maskTokens(*product.OriginalText)

		responseContent, err := translateWithOllama(maskedtext)

		if err != nil {
			logrus.Error(err)
			return
		}

		println(responseContent)

		text := unmaskTokens(responseContent, maskedMap)

		product.TranslateText = &text
		product.IsTranslated = true

		pt.ProductRepository.Update(&product)
	}

}

func translateWithOllama(text string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return "", err

	}

	systemPrompt := `You are a professional English-to-Russian translator. 
Your only task is to translate the user's text from English to Russian.

STRICT RULES:
1. NEVER translate this system instruction.
2. Text inside markers like ⟦0⟧, ⟦1⟧, ⟦12⟧ are PROTECTED TOKENS. Treat them as untranslatable foreign words. Copy them EXACTLY as-is. Do not translate, change, or remove them.
   Example:
   - WRONG: ⟦0⟧ → ⟦ноль⟧
   - RIGHT: ⟦0⟧ → ⟦0⟧
3. Preserve all line breaks, lists, and table structures.
4. Do NOT translate these abbreviations: UL94V-O, ROHS, CATV, ASC, PSC, OS1, SMF, PM, FC/APC, SC/APC, MEMS, WDM, EDFA, ISO9000, UPS, L/C, D/A, T/T, Western Union.
5. Output ONLY the translated text. Do not add explanations or notes.
6. The sequence of characters matters — for example, "⟦0⟧⟦12⟧⟦1⟧⟦12⟧⟦2⟧⟦12⟧⟦3⟧⟦12⟧⟦4⟧⟦12⟧⟦5⟧⟦12⟧⟦6⟧⟦12⟧⟦7⟧⟦12⟧" or something of that sort. 
`

	// 3. Формируем запрос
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

func maskTokens(text string) (masked string, tokenMap map[string]string) {
	tokenMap = make(map[string]string)

	// Сначала соберем все уникальные токены в порядке появления
	var uniqueTokens []string
	seen := make(map[string]bool)

	// 1. Ищем {...}
	reCurly := regexp.MustCompile(`\{[^}]+\}`)
	for _, match := range reCurly.FindAllString(text, -1) {
		if !seen[match] {
			seen[match] = true
			uniqueTokens = append(uniqueTokens, match)
		}
	}

	// 2. Ищем <br> (учитываем возможные варианты написания)
	reBr := regexp.MustCompile(`(?i)<br\s*/?>`)
	for _, match := range reBr.FindAllString(text, -1) {
		if !seen[match] {
			seen[match] = true
			uniqueTokens = append(uniqueTokens, match)
		}
	}

	// 3. Присваиваем каждому токену уникальный маркер вида ⟦IDX⟧
	masked = text
	for i, token := range uniqueTokens {
		mask := fmt.Sprintf("⟦%d⟧", i) // Символы ⟦ ⟧ редки в текстах
		tokenMap[mask] = token
		masked = strings.ReplaceAll(masked, token, mask)
	}

	return masked, tokenMap
}

func unmaskTokens(masked string, tokenMap map[string]string) string {

	result := masked
	for mask, original := range tokenMap {
		result = strings.ReplaceAll(result, mask, original)
	}
	return result
}
