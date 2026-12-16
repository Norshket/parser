package domain

import "gorm.io/gorm"

type ProductImage struct {
	gorm.Model
	Title     string
	Url       string
	ProductId uint
	ImageType ImageType
}

type ImageType int

const (
	PreviewImageType ImageType = iota
	DescriptionImageType
)

func NewProductImage(title, url string, productId uint, imageType ImageType) *ProductImage {
	return &ProductImage{
		Title:     title,
		Url:       url,
		ProductId: productId,
		ImageType: imageType,
	}
}
