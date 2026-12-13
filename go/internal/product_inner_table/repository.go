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

func (r *ProductInnerTableRepository) List() ([]ProductInnerTable, error) {

	var productTables []ProductInnerTable
	result := r.DB.
		Find(&productTables)

	if result.Error != nil {
		return nil, result.Error
	}

	return productTables, nil
}

func (r *ProductInnerTableRepository) Update(productTable *ProductInnerTable) (*ProductInnerTable, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(productTable)

	if result.Error != nil {
		return nil, result.Error
	}

	return productTable, nil
}
