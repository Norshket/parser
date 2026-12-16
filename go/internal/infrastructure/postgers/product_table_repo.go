package postgers

import (
	"gorm.io/gorm/clause"

	"parser/internal/domain"
	"parser/pkg/db"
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

func (r *ProductInnerTableRepository) Create(productInnerTable *domain.ProductTable) (*domain.ProductTable, error) {
	result := r.DB.Create(productInnerTable)

	if result.Error != nil {
		return nil, result.Error
	}

	return productInnerTable, nil
}

func (r *ProductInnerTableRepository) List() ([]domain.ProductTable, error) {
	var productTables []domain.ProductTable
	result := r.DB.
		Find(&productTables)

	if result.Error != nil {
		return nil, result.Error
	}

	return productTables, nil
}

func (r *ProductInnerTableRepository) Update(productTable *domain.ProductTable) (*domain.ProductTable, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(productTable)

	if result.Error != nil {
		return nil, result.Error
	}

	return productTable, nil
}
