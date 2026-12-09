package product_image

import "parser/pkg/db"

type ProductImageRepositoryDeps struct {
	DB *db.DB
}

type ProductImageRepository struct {
	DB *db.DB
}

func NewProductImageRepository(deps ProductImageRepositoryDeps) *ProductImageRepository {
	return &ProductImageRepository{
		DB: deps.DB,
	}
}

func (r *ProductImageRepository) Create(productImage *ProductImage) (*ProductImage, error) {
	result := r.DB.Create(productImage)

	if result.Error != nil {
		return nil, result.Error
	}

	return productImage, nil
}
