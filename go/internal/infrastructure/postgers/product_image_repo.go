package postgers

import (
	"parser/internal/domain"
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

func (r *ProductImageRepository) List() ([]domain.ProductImage, error) {
	var products = make([]domain.ProductImage, 0)
	result := r.DB.
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductImageRepository) Create(productImage *domain.ProductImage) (*domain.ProductImage, error) {
	result := r.DB.Create(productImage)

	if result.Error != nil {
		return nil, result.Error
	}

	return productImage, nil
}

func (r *ProductImageRepository) Update(productImage *domain.ProductImage) (*domain.ProductImage, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(productImage)

	if result.Error != nil {
		return nil, result.Error
	}

	return productImage, nil
}
