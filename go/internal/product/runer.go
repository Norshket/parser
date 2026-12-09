package product

import (
	"parser/configs"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"github.com/sirupsen/logrus"
)

type ProductRunerDeps struct {
	ProductRepository        *ProductRepository
	ProductInnerTableService *product_inner_table.ProductInnerTableService
	ProductImageService      *product_image.ProductImageService
	Config                   *configs.Config
}

type ProductRuner struct {
	ProductRepository        *ProductRepository
	ProductInnerTableService *product_inner_table.ProductInnerTableService
	ProductImageService      *product_image.ProductImageService
	Config                   *configs.Config
}

func NewProductRuner(deps ProductRunerDeps) *ProductRuner {
	return &ProductRuner{
		ProductRepository:        deps.ProductRepository,
		ProductInnerTableService: deps.ProductInnerTableService,
		ProductImageService:      deps.ProductImageService,
		Config:                   deps.Config}
}

func getSelectors() []string {
	return []string{
		".preview-container a",
		".float-right table",
		".detail-title",
		".desc div",
		".desc p",
		".desc ol",
		".desc ul",
		".desc table",
		".desc img",
	}
}

func (r *ProductRuner) Run() {
	products, err := r.ProductRepository.List()
	if err != nil {
		logrus.Error(err)
		return
	}

	for _, product := range products {

		logrus.Info("________________________")
		logrus.Info(product.Url)

		c := colly.NewCollector()
		descriptionTableCount := 0
		imageCount := 0

		var text string
		c.OnHTML("body", func(e *colly.HTMLElement) {
			e.DOM.Find(strings.Join(getSelectors(), ", ")).Each(func(i int, s *goquery.Selection) {

				if !s.Is("table") && s.Closest("table").Length() > 0 {
					return
				}

				switch {

				case s.Is(".preview-container a"):
					imageCount++
					imageTitle := "{image_prev_" + strconv.Itoa(imageCount) + "}"
					r.ProductImageService.SaveImageForAtr("href", s, imageTitle, product.ID, 1)

				case s.Is(".desc img"):
					imageCount++
					imageTitle := "{image_desc_" + strconv.Itoa(imageCount) + "}"
					r.ProductImageService.SaveImageForAtr("data-original", s, imageTitle, product.ID, 2)

				case s.Is(".float-right table"):
					tableTitle := "{pay_information_table}"
					r.ProductInnerTableService.SaveTable(s, tableTitle, product.ID, 1)

				case s.Is(".detail-title"):
					tableTitle := "{product_details_table}"
					detail := s.Next()
					if !detail.Is("table") {
						return
					}
					r.ProductInnerTableService.SaveTable(detail, tableTitle, product.ID, 2)

				case s.Is(".desc div"):
					if s.Find("p").Length() > 0 || s.Find("div").Length() > 0 {
						return
					}
					content := strings.TrimSpace(s.Text())
					if content == "" || content == "\u00a0" {
						return
					}
					text += content + "<br>"

				case s.Is(".desc p"):
					content := strings.TrimSpace(s.Text())
					if content != "" && content != "\u00a0" {
						text += content + "<br>"
					}

				case s.Is(".desc ol"), s.Is(".desc ul"):
					s.Find("li").Each(func(_ int, li *goquery.Selection) {
						content := strings.TrimSpace(li.Text())
						if content != "" {
							text += "-" + content + "<br>"
						}
					})

				case s.Is(".desc table"):
					descriptionTableCount++
					tableTitle := "{desc_table_" + strconv.Itoa(descriptionTableCount) + "}"
					text += tableTitle + "<br>"
					r.ProductInnerTableService.SaveTable(s, tableTitle, product.ID, 3)
				}
			})
		})
		if err := c.Visit(product.Url); err != nil {
			logrus.Error(err)
			continue
		}

		product.OriginalText = &text

		_, err := r.ProductRepository.Update(&product)
		if err != nil {
			logrus.Error(err)
			return
		}
	}

}
