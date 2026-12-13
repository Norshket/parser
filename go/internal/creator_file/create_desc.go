package creator_file

import (
	"os"
	"parser/internal/product"
	"parser/pkg/dir_worker"
	"parser/pkg/file_worker"
	"parser/pkg/ollama_client"
	"path/filepath"
)

func getDescPrompt() (string, error) {
	promptPath := filepath.Join("prompts", "format_prompt.md")
	prompt, err := os.ReadFile(promptPath)
	if err != nil {
		return "", err
	}

	return string(prompt), err
}

func creteDescription(formater *ollama_client.OllamaClient, product product.Product, dirPath string, prompt string) error {
	dirName, err := dir_worker.Make(dirPath)
	if err != nil {
		return err
	}

	formatedText, err := formater.Format(prompt, *product.TranslateText)
	if err != nil {
		return err
	}

	err = file_worker.CreateTextFile(filepath.Join(dirName, "desc.txt"), []byte(formatedText))
	if err != nil {
		return err
	}

	return err
}
