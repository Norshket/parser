package product_inner_table

import (
	"parser/pkg/db"

	"gorm.io/gorm/clause"
)

type ProductInnerTableRepositoryDeps struct {
	DB *db.DB
}

type ProductInnerTableRepository struct {
	DB *db.DB
}

func NewProductInnerTableRepository(deps ProductInnerTableRepositoryDeps) *ProductInnerTableRepository {
	return &ProductInnerTableRepository{
		DB: deps.DB,
	}
}

func (r *ProductInnerTableRepository) Create(productInnerTable *ProductInnerTable) (*ProductInnerTable, error) {
	result := r.DB.Create(productInnerTable)

	if result.Error != nil {
		return nil, result.Error
	}

	return productInnerTable, nil
}

func (r *ProductInnerTableRepository) GetNotTranslatedRecords() ([]ProductInnerTable, error) {

	var products []ProductInnerTable
	result := r.DB.
		Where("is_translated = false").
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductInnerTableRepository) Update(productTable *ProductInnerTable) (*ProductInnerTable, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(productTable)

	if result.Error != nil {
		return nil, result.Error
	}

	return productTable, nil
}
