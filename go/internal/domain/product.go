package domain

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Url           string
	Title         string
	OriginalText  *string
	TranslateText *string
	IsTranslated  bool
}

func NewProduct(title, url string) *Product {
	return &Product{
		Title: title,
		Url:   url,
	}
}
