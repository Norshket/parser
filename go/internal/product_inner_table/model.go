package product_inner_table

import "gorm.io/gorm"

type ProductInnerTable struct {
	gorm.Model
	Title          string
	Value          string
	ProductId      uint
	TableType      int
	TranslateValue *string
	IsTranslated   bool
}

func NewProductInnerTable(title, value string, productId uint, tableType int) *ProductInnerTable {
	return &ProductInnerTable{
		Title:     title,
		Value:     value,
		ProductId: productId,
		TableType: tableType,
	}
}
