package file_creator

import (
	"errors"
	"fmt"
	"os"
	"parser/internal/domain"
	"parser/internal/infrastructure/ollama"
	"parser/internal/infrastructure/postgers"
	"parser/pkg/dir_worker"
	"parser/pkg/file_worker"
	"path/filepath"
	"strconv"
)

type FileCreatorDeps struct {
	ProductRepository *postgers.ProductRepository
	LlmClient         *ollama.OllamaClient
}

type FileCreator struct {
	ProductRepository *postgers.ProductRepository
	LlmClient         *ollama.OllamaClient
}

func NewFileCreator(deps FileCreatorDeps) *FileCreator {
	return &FileCreator{
		ProductRepository: deps.ProductRepository,
		LlmClient:         deps.LlmClient,
	}
}

func (c *FileCreator) CreateDescription() error {
	prompt, err := c.getDescPrompt()
	if err != nil {
		return err
	}

	products, err := c.ProductRepository.List()
	if err != nil {
		return err
	}

	var arrSlice []error
	for _, product := range products {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(product.ID)))

		if err := c.creteDescription(product, dirPath, prompt); err != nil {
			arrSlice = append(arrSlice, err)
			continue
		}
		fmt.Println("Done.", product.ID)
	}

	return errors.Join(arrSlice...)
}

func (c *FileCreator) getDescPrompt() (string, error) {
	promptPath := filepath.Join("prompts", "format_prompt.md")
	prompt, err := os.ReadFile(promptPath)
	if err != nil {
		return "", err
	}

	return string(prompt), err
}

func (c *FileCreator) creteDescription(product domain.Product, dirPath string, prompt string) error {
	dirName, err := dir_worker.Make(dirPath)
	if err != nil {
		return err
	}

	formatedText, err := c.LlmClient.Format(prompt, *product.TranslateText)
	if err != nil {
		return err
	}

	err = file_worker.CreateTextFile(filepath.Join(dirName, "desc.txt"), []byte(formatedText))
	if err != nil {
		return err
	}

	return err
}

func (c *FileCreator) CreateReference() error {
	products, err := c.ProductRepository.List()
	if err != nil {
		return err
	}

	var arrSlice []error

	for _, product := range products {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(product.ID)))
		dirName, err := dir_worker.Make(dirPath)
		if err != nil {
			arrSlice = append(arrSlice, err)
		}

		htmlContent := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<meta http-equiv="refresh" content="0; url=%s">
	<title>Redirecting...</title>
</head>
<body>
	<p>Если вы не перенаправлены автоматически, <a href="%s">нажмите здесь</a>.</p>
</body>
</html>`, product.Url, product.Url)

		fileName := filepath.Join(dirName, "product_link.html")
		err = file_worker.CreateTextFile(fileName, []byte(htmlContent))
		if err != nil {
			arrSlice = append(arrSlice, err)
		}
		fmt.Printf("Файл %s создан. Откройте его в браузере.\n", fileName)
	}
	return errors.Join(arrSlice...)
}
