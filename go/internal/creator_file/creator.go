package creator_file

import (
	"errors"
	"fmt"
	"os"
	"parser/internal/product"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"parser/pkg/formater"
	"path/filepath"
	"regexp"

	"github.com/sirupsen/logrus"
)

type CreatorDeps struct {
	ProductRepository           *product.ProductRepository
	ProductImageRepository      *product_image.ProductImageRepository
	ProductInnerTableRepository *product_inner_table.ProductInnerTableRepository
}

type Creator struct {
	ProductRepository           *product.ProductRepository
	ProductImageRepository      *product_image.ProductImageRepository
	ProductInnerTableRepository *product_inner_table.ProductInnerTableRepository
}

func NewCreator(deps CreatorDeps) *Creator {
	return &Creator{
		ProductRepository:           deps.ProductRepository,
		ProductImageRepository:      deps.ProductImageRepository,
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
	}
}

func (creator *Creator) CreateDescriptionFile() error {
	products, err := creator.ProductRepository.List()
	if err != nil {
		return err
	}

	for _, product := range products {
		dirName, err := creator.createDirectory(product.Title)
		if err != nil {
			return err
		}

		path := filepath.Join(dirName, "desc.txt")
		file, err := os.Create(path)
		if err != nil {
			return err
		}
		defer file.Close()

		re := regexp.MustCompile("<br>")
		text := re.ReplaceAllLiteralString(*product.TranslateText, "\n")

		prompt := `You are a professional technical editor and formatter. Your task is to format the provided Russian text about "Внутренний гибридный оптический кабель" into a clean, well-structured document.

Instructions:

Structure the content into logical sections with clear headings (use Markdown headings like ## or ###). Suggested sections:

Product Overview / Description

Key Features (convert the bullet points ● into a proper Markdown list)

Technical Specifications (placeholders {desc_table_1}, {desc_table_2}, {desc_table_3}, {desc_table_4} should remain as placeholders, but you may label them clearly, e.g., "Table 1: ...")

Applications / Use Cases

Certifications & Compliance

Packaging & Delivery

Frequently Asked Questions (FAQ)

Fix any obvious typos or awkward phrasing (e.g., "удачного электропитания" → "удалённого электропитания", "разъём" vs "разъем" consistency). Keep the meaning intact.

Format the FAQ section as a proper Q&A list (e.g., using bold for questions and regular text for answers, or a table).

Do not translate the text — keep it in Russian. Do not add new information.

Preserve all placeholders ({desc_table_1}, etc.) exactly as they are.

Output the formatted text in Markdown format. Do not include any introductory or concluding remarks — just the formatted document.`

		formatedText, err := formater.Format(prompt, text)

		println(formatedText)

		if err != nil {
			logrus.Error(err)
		}

		_, err = file.Write([]byte(formatedText))

		if err != nil {
			logrus.Error(err)
		}

		fmt.Println("Done.", product.ID)

		break
		//creator.formatText(*product.TranslateText)
	}

	return nil
}

func (creator *Creator) CreateTable(name string) string {
	path := "asd"
	return path
}

func (creator *Creator) CreateImage(name string) string {
	path := "asd"
	return path
}

func (creator *Creator) formatText(text string) string {

	//qwen2.5:7b

	return ""
}

func (creator *Creator) createDirectory(name string) (string, error) {

	path := filepath.Join("product_carts", name)
	exist, err := dirExists(path)
	if err != nil {
		return "", err
	}
	if exist {
		return path, nil
	}

	err = os.Mkdir(path, 0755)
	if err != nil {
		return "", err
	}

	return path, nil
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)

	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
