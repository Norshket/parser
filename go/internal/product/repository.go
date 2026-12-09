package product

import (
	"parser/pkg/db"

	"gorm.io/gorm/clause"
)

type ProductRepositoryDeps struct {
	DB *db.DB
}

type ProductRepository struct {
	DB *db.DB
}

func NewProductRepository(deps ProductRepositoryDeps) *ProductRepository {
	return &ProductRepository{
		DB: deps.DB,
	}
}

func (r *ProductRepository) List() ([]Product, error) {

	var products = make([]Product, 0)
	result := r.DB.Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductRepository) GetNotTranslatedRecords() ([]Product, error) {

	var products = []Product{}
	result := r.DB.
		Where("is_translated = false").
		//Where("id=18").
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductRepository) Create(product *Product) (*Product, error) {
	result := r.DB.Create(product)

	if result.Error != nil {
		return nil, result.Error
	}

	return product, nil
}

func (r *ProductRepository) Update(product *Product) (*Product, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(product)

	if result.Error != nil {
		return nil, result.Error
	}

	return product, nil
}
