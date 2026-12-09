package product_image

import "gorm.io/gorm"

type ProductImage struct {
	gorm.Model
	Title     string
	Url       string
	ProductId uint
	ImageType int
}

func NewProductImage(title, url string, productId uint, imageType int) *ProductImage {
	return &ProductImage{
		Title:     title,
		Url:       url,
		ProductId: productId,
		ImageType: imageType,
	}
}
