package product_inner_table

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/sirupsen/logrus"
)

type ProductInnerTableService struct {
	ProductInnerTableRepository *ProductInnerTableRepository
}

type ProductInnerTableServiceDeps struct {
	ProductInnerTableRepository *ProductInnerTableRepository
}

func NewProductInnerTableService(deps ProductInnerTableServiceDeps) *ProductInnerTableService {
	return &ProductInnerTableService{
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
	}
}

func (ps *ProductInnerTableService) SaveTable(s *goquery.Selection, tableTitle string, productId uint, tableType int) {
	tableBody, err := s.Html()
	if err != nil {
		logrus.Error(err)
		return
	}

	table := "<table>" + tableBody + "</table>"
	descriptionTable := NewProductInnerTable(tableTitle, table, productId, tableType)
	_, err = ps.ProductInnerTableRepository.Create(descriptionTable)
	if err != nil {
		logrus.Error(err)
		return
	}

}
