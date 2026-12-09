package product

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Url           string
	CatalogPageId uint
	Title         string
	OriginalText  *string
	TranslateText *string
	IsTranslated  bool
}

func NewProduct(title, url string, catalogPageID uint) *Product {
	return &Product{
		Title:         title,
		Url:           url,
		CatalogPageId: catalogPageID,
	}
}
