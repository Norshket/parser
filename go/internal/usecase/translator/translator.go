package translator

import (
	"errors"
	"fmt"
	"os"
	"parser/internal/infrastructure/ollama"
	"parser/internal/infrastructure/postgers"
	"path/filepath"
	"regexp"
	"strings"
)

type TranslatorDeps struct {
	ProductRepository *postgers.ProductRepository
	LlmClient         *ollama.OllamaClient
}

type Translator struct {
	ProductRepository *postgers.ProductRepository
	LlmClient         *ollama.OllamaClient
}

func NewTranslator(deps TranslatorDeps) *Translator {
	return &Translator{
		ProductRepository: deps.ProductRepository,
		LlmClient:         deps.LlmClient,
	}
}

func (t *Translator) Translate() error {

	products, err := t.ProductRepository.GetNotTranslatedRecords()
	if err != nil {
		return err
	}

	path := filepath.Join("prompts", "translate_prompt.md")
	prompt, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var arrSlice []error
	for _, product := range products {

		maskedText, maskedMap := maskTokens(*product.OriginalText)
		responseContent, err := t.LlmClient.Translate(string(prompt), maskedText)
		if err != nil {
			arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))
		}

		text := unmaskTokens(responseContent, maskedMap)

		product.TranslateText = &text
		product.IsTranslated = true

		if _, err = t.ProductRepository.Update(&product); err != nil {
			arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))
		}
	}

	return errors.Join(arrSlice...)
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
