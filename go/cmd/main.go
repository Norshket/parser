package main

import (
	"parser/configs"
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
	//catalogPageRepository := catalogPage.NewCatalogPageRepository(catalogPage.CatalogPageRepositoryDeps{DB: db})
	productRepository := product.NewProductRepository(product.ProductRepositoryDeps{DB: db})
	productInnerTableRepository := product_inner_table.NewProductInnerTableRepository(product_inner_table.ProductInnerTableRepositoryDeps{DB: db})
	productImageRepository := product_image.NewProductImageRepository(product_image.ProductImageRepositoryDeps{DB: db})

	////Sevices
	//productInnerTableService := product_inner_table.NewProductInnerTableService(product_inner_table.ProductInnerTableServiceDeps{ProductInnerTableRepository: productInnerTableRepository})
	//productImageService := product_image.NewProductImageService(product_image.ProductImageServiceDeps{
	//	ProductImageRepository: productImageRepository,
	//	Config:                 config,
	//})

	////Runers
	//catalogRuner := catalogPage.NewCatalogRuner(catalogPage.CatalogRunerDeps{
	//	ProductRepository:     productRepository,
	//	CatalogPageRepository: catalogPageRepository,
	//	Config:                config,
	//})
	//productRuner := product.NewProductRuner(product.ProductRunerDeps{
	//	ProductRepository:        productRepository,
	//	ProductInnerTableService: productInnerTableService,
	//	ProductImageService:      productImageService,
	//	Config:                   config,
	//})

	//productTransalter := product.NewProductTransalter(product.ProductTransalterDeps{
	//	ProductRepository:        productRepository,
	//	ProductInnerTableService: productInnerTableService,
	//	ProductImageService:      productImageService,
	//	Config:                   config,
	//})
	//
	//productTableTranslater := product_inner_table.NewProductTableTranslate(product_inner_table.ProductTableTranslateDeps{
	//	ProductInnerTableRepository: productInnerTableRepository,
	//})

	//catalogRuner.RunPages()
	//catalogRuner.RunPage()
	//productRuner.Run()
	//productTransalter.Translate()
	//productTableTranslater.Translate()

	creator := creator_file.NewCreator(creator_file.CreatorDeps{
		ProductRepository:           productRepository,
		ProductInnerTableRepository: productInnerTableRepository,
		ProductImageRepository:      productImageRepository,
	})

	//err := creator.CreateDescriptionFile()
	//if err != nil {
	//	panic(err)
	//}

	err := creator.CreateImage()
	if err != nil {
		panic(err)
	}

}
