package postgers

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"parser/internal/domain"
	"parser/pkg/db"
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

func (r *ProductRepository) List() ([]domain.Product, error) {
	products := make([]domain.Product, 0)
	result := r.DB.
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductRepository) GetNotTranslatedRecords() ([]domain.Product, error) {
	var products []domain.Product
	result := r.DB.
		Where("is_translated = false AND original_text is not null").
		Find(&products)

	if result.Error != nil {
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductRepository) Create(product *domain.Product) (*domain.Product, error) {
	result := r.DB.Create(product)

	if result.Error != nil {
		return nil, result.Error
	}

	return product, nil
}

func (r *ProductRepository) FindOrCreateByURL(product *domain.Product) (*domain.Product, error) {
	var result domain.Product

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("url = ?", product.Url).First(&result).Error
		if err == nil {
			return nil
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if err = tx.Create(product).Error; err == nil {
			return err
		}
		result = *product
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *ProductRepository) Update(product *domain.Product) (*domain.Product, error) {
	result := r.DB.Clauses(clause.Returning{}).Updates(product)

	if result.Error != nil {
		return nil, result.Error
	}

	return product, nil
}
