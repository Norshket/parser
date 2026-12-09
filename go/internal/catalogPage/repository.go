package catalogPage

import "parser/pkg/db"

type CatalogPageRepositoryDeps struct {
	DB *db.DB
}

type CatalogPageRepository struct {
	DB *db.DB
}

func NewCatalogPageRepository(deps CatalogPageRepositoryDeps) *CatalogPageRepository {
	return &CatalogPageRepository{
		DB: deps.DB,
	}
}

func (r *CatalogPageRepository) Create(catalogPage *CatalogPage) (*CatalogPage, error) {
	result := r.DB.Create(catalogPage)

	if result.Error != nil {
		return nil, result.Error
	}

	return catalogPage, nil
}

func (r *CatalogPageRepository) List() ([]CatalogPage, error) {

	var pages = []CatalogPage{}
	result := r.DB.Find(&pages)

	if result.Error != nil {
		return nil, result.Error
	}

	return pages, nil
}
