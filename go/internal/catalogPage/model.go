package catalogPage

import "gorm.io/gorm"

type CatalogPage struct {
	gorm.Model
	Url      string
	IsParsed *bool
}

func NewCatalogPage(url string) *CatalogPage {
	return &CatalogPage{
		Url: url,
	}
}
