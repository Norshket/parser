package creator_file

import (
	"context"
	"fmt"
	"parser/internal/product"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"parser/pkg/dir_worker"
	"parser/pkg/file_worker"
	"parser/pkg/ollama_client"
	"path/filepath"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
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
	prompt, err := getDescPrompt()
	if err != nil {
		logrus.Error("Ошибка при чтении файла:", err)
		return err
	}

	products, err := creator.ProductRepository.List()
	if err != nil {
		logrus.Error(err)
		return err
	}

	formater := ollama_client.NewOllamaClient(ollama_client.OllamaClientDeps{Model: "qwen2.5:7b", Timeout: 10 * time.Second})

	for _, product := range products {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(product.ID)))
		err := creteDescription(formater, product, dirPath, prompt)
		if err != nil {
			logrus.Error(err)
			continue
		}
		fmt.Println("Done.", product.ID)
	}

	return nil
}

func (creator *Creator) CreateTables() error {
	productTables, err := creator.ProductInnerTableRepository.List()
	if err != nil {
		logrus.Error(err)
		return err
	}

	for _, table := range productTables {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(table.ProductId)))
		dirName, err := dir_worker.Make(dirPath)
		if err != nil {
			return err
		}
		CreateTable(dirName, table)
	}
	return nil
}

func (creator *Creator) CreateLinks() error {
	products, err := creator.ProductRepository.List()
	if err != nil {
		logrus.Error(err)
		return err
	}

	for _, product := range products {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(product.ID)))
		dirName, err := dir_worker.Make(dirPath)
		if err != nil {
			return err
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
			logrus.Error("Ошибка создания файла:", err.Error())
		}
		fmt.Println("Файл redirect.html создан. Откройте его в браузере.")
	}
	return nil
}

func (creator *Creator) CreateImage() error {
	productImages, err := creator.ProductImageRepository.List()
	if err != nil {
		logrus.Error(err)
		return err
	}

	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(8)

	for _, img := range productImages {
		g.Go(func() error {
			if err := downloadImage(ctx, img); err != nil {
				logrus.Error(err.Error())
			}
			return nil
		})
	}
	return g.Wait()
}
