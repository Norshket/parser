package main

import (
	"parser/configs"
	"parser/internal/catalog_page"
	"parser/internal/creator_file"
	"parser/internal/product"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"parser/pkg/db"
)

func main() {

	config := configs.NewConfig()
	db := db.NewDB(*config)

	//Repository
	catalogPageRepository := catalog_page.NewCatalogPageRepository(catalog_page.CatalogPageRepositoryDeps{DB: db})
	productRepository := product.NewProductRepository(product.ProductRepositoryDeps{DB: db})
	productInnerTableRepository := product_inner_table.NewProductInnerTableRepository(product_inner_table.ProductInnerTableRepositoryDeps{DB: db})
	productImageRepository := product_image.NewProductImageRepository(product_image.ProductImageRepositoryDeps{DB: db})

	//Sevices
	productInnerTableService := product_inner_table.NewProductInnerTableService(product_inner_table.ProductInnerTableServiceDeps{ProductInnerTableRepository: productInnerTableRepository})
	productImageService := product_image.NewProductImageService(product_image.ProductImageServiceDeps{
		ProductImageRepository: productImageRepository,
		Config:                 config,
	})

	//Runers
	catalogRuner := catalog_page.NewCatalogRuner(catalog_page.CatalogRunerDeps{
		ProductRepository:     productRepository,
		CatalogPageRepository: catalogPageRepository,
		Config:                config,
	})
	productRuner := product.NewProductRuner(product.ProductRunerDeps{
		ProductRepository:        productRepository,
		ProductInnerTableService: productInnerTableService,
		ProductImageService:      productImageService,
		Config:                   config,
	})

	productTransalter := product.NewProductTransalter(product.ProductTransalterDeps{
		ProductRepository:        productRepository,
		ProductInnerTableService: productInnerTableService,
		ProductImageService:      productImageService,
		Config:                   config,
	})

	catalogRuner.RunPages()
	catalogRuner.RunPage()
	productRuner.Run()
	productTransalter.Translate()

	creator := creator_file.NewCreator(creator_file.CreatorDeps{
		ProductRepository:           productRepository,
		ProductInnerTableRepository: productInnerTableRepository,
		ProductImageRepository:      productImageRepository,
	})

	if err := creator.CreateDescriptionFile(); err != nil {
		panic(err)
	}

	if err := creator.CreateLinks(); err != nil {
		panic(err)
	}

	if err := creator.CreateImage(); err != nil {
		panic(err)
	}

	if err := creator.CreateTables(); err != nil {
		panic(err)
	}

}
