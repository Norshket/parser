package domain

import "gorm.io/gorm"

type ProductTable struct {
	gorm.Model
	Title          string
	Value          string
	ProductId      uint
	TableType      TableType
	TranslateValue *string
	IsTranslated   bool
}

type TableType int

const (
	InformationTableType TableType = iota
	DetailsTableType
	DescriptionTableType
)

func NewProductTable(title, value string, productId uint, tableType TableType) *ProductTable {
	return &ProductTable{
		Title:     title,
		Value:     value,
		ProductId: productId,
		TableType: tableType,
	}
}
