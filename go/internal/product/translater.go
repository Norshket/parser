package product

import (
	"fmt"
	"os"
	"parser/configs"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"parser/pkg/ollama_client"
	"path/filepath"
	"regexp"
	"strings"
	"time"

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

	path := filepath.Join("prompts", "translate_prompt.md")
	prompt, err := os.ReadFile(path)
	if err != nil {
		logrus.Error(err)
		return
	}

	translate := ollama_client.NewOllamaClient(ollama_client.OllamaClientDeps{Model: "translategemma:latest", Timeout: 10 * time.Second})

	for _, product := range products {

		maskedText, maskedMap := maskTokens(*product.OriginalText)
		responseContent, err := translate.Translate(string(prompt), maskedText)
		if err != nil {
			logrus.Error(err)
		}

		text := unmaskTokens(responseContent, maskedMap)

		product.TranslateText = &text
		product.IsTranslated = true

		if _, err = pt.ProductRepository.Update(&product); err != nil {
			logrus.Error(err)
		}
	}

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
