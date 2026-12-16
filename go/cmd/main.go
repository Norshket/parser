package main

import (
	"time"

	"github.com/sirupsen/logrus"

	"parser/configs"
	"parser/internal/infrastructure/ollama"
	"parser/internal/infrastructure/postgers"
	"parser/internal/usecase/file_creator"
	"parser/internal/usecase/image_saver"
	"parser/internal/usecase/parser"
	"parser/internal/usecase/table_builder"
	"parser/internal/usecase/translator"
	"parser/pkg/db"
)

func main() {
	config := configs.NewConfig()
	db := db.NewDB(*config)

	productRepository := postgers.NewProductRepository(postgers.ProductRepositoryDeps{DB: db})
	productInnerTableRepository := postgers.NewProductInnerTableRepository(postgers.ProductInnerTableRepositoryDeps{DB: db})
	productImageRepository := postgers.NewProductImageRepository(postgers.ProductImageRepositoryDeps{DB: db})

	productParser := parser.NewParser(parser.ParserDeps{
		ProductRepository:           productRepository,
		ProductInnerTableRepository: productInnerTableRepository,
		ProductImageRepository:      productImageRepository,
		Config:                      config,
	})

	if err := productParser.Parse(); err != nil {
		logrus.Errorf("Ошибка парсинга %+v", err)
		return
	}

	translateLlmClient := ollama.NewOllamaClient(ollama.OllamaClientDeps{Model: "translategemma:latest", Timeout: 10 * time.Second})

	productTranslator := translator.NewTranslator(translator.TranslatorDeps{
		ProductRepository: productRepository,
		LlmClient:         translateLlmClient,
	})

	if err := productTranslator.Translate(); err != nil {
		logrus.Errorf("Ошибка перевода : %+v", err)
		return
	}

	formatLlmClient := ollama.NewOllamaClient(ollama.OllamaClientDeps{Model: "qwen2.5:7b", Timeout: 10 * time.Second})
	fileCreator := file_creator.NewFileCreator(file_creator.FileCreatorDeps{
		ProductRepository: productRepository,
		LlmClient:         formatLlmClient,
	})
	if err := fileCreator.CreateDescription(); err != nil {
		logrus.Errorf("Ошибка создания файла : %+v", err)
		return
	}
	if err := fileCreator.CreateReference(); err != nil {
		logrus.Errorf("Ошибка создания ссылки : %+v", err)
		return
	}

	imageSaver := image_saver.NewImageSaver(image_saver.ImageSaverDeps{
		ProductImageRepository: productImageRepository,
	})
	if err := imageSaver.CreateImages(); err != nil {
		logrus.Errorf("Ошибка создания ссылки : %+v", err)
	}

	tableBuilder := table_builder.NewTableBuilder(table_builder.TableBuilderDeps{
		ProductInnerTableRepository: productInnerTableRepository,
	})
	if err := tableBuilder.Build(); err != nil {
		logrus.Errorf("Ошибка создания ссылки : %+v", err)
		return
	}
}
