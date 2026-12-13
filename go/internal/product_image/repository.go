package product_image

import (
	"parser/pkg/db"

	"gorm.io/gorm/clause"
)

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

func (r *ProductImageRepository) List() ([]ProductImage, error) {
	var products = make([]ProductImage, 0)
	result := r.DB.
		Where("url = ?", "https://www.yogelfiber.com/photo/yogelfiber/editor/20200915170320_43975.png").
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductImageRepository) Create(productImage *ProductImage) (*ProductImage, error) {
	result := r.DB.Create(productImage)

	if result.Error != nil {
		return nil, result.Error
	}

	return productImage, nil
}

func (r *ProductImageRepository) Update(productImage *ProductImage) (*ProductImage, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(productImage)

	if result.Error != nil {
		return nil, result.Error
	}

	return productImage, nil
}
