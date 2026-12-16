package parser

import (
	"errors"
	"fmt"
	"parser/configs"
	"parser/internal/domain"
	"parser/internal/infrastructure/postgers"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"github.com/sirupsen/logrus"
)

type ParserDeps struct {
	ProductRepository           *postgers.ProductRepository
	ProductInnerTableRepository *postgers.ProductInnerTableRepository
	ProductImageRepository      *postgers.ProductImageRepository
	Config                      *configs.Config
}

type Parser struct {
	ProductRepository           *postgers.ProductRepository
	ProductInnerTableRepository *postgers.ProductInnerTableRepository
	ProductImageRepository      *postgers.ProductImageRepository
	Config                      *configs.Config
}

func NewParser(deps ParserDeps) *Parser {
	return &Parser{
		ProductRepository:           deps.ProductRepository,
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
		ProductImageRepository:      deps.ProductImageRepository,
		Config:                      deps.Config,
	}
}

func (p *Parser) Parse() error {
	//создание пустых товаров
	if err := p.parseEmptyProduct(); err != nil {
		return err
	}

	//Парсинг детальной информации о товарах
	if err := p.detailParser(); err != nil {
		return err
	}

	return nil
}

func (p *Parser) parseEmptyProduct() error {

	c := colly.NewCollector(
		colly.URLFilters(regexp.MustCompile(`^https://www\.yogelfiber\.com/products(-p\d+)?\.html$`)),
	)
	c.OnError(func(_ *colly.Response, err error) {
		logrus.Errorf("colly error: %v", err)
	})

	var arrSlice []error

	c.OnHTML("body", func(e *colly.HTMLElement) {
		e.DOM.Find(".item-title a").Each(func(i int, s *goquery.Selection) {
			link, ok := s.Attr("href")
			if !ok || link == "" {
				arrSlice = append(arrSlice, fmt.Errorf("некорректная ссылка товара: %s", link))
				return
			}

			title := s.Text()
			url := p.Config.ParseSite + link
			_, err := p.ProductRepository.FindOrCreateByURL(domain.NewProduct(title, url))
			if err != nil {
				arrSlice = append(arrSlice, err)
				return
			}
		})

		e.DOM.Find(".pagelist a[href]").Each(func(i int, s *goquery.Selection) {
			href, ok := s.Attr("href")
			if !ok || href == "" {
				arrSlice = append(arrSlice, fmt.Errorf("некорректная ссылка товара: %s", href))
				return
			}
			err := c.Visit(e.Request.AbsoluteURL(href))
			if err != nil {
				arrSlice = append(arrSlice, err)
				return
			}
		})
	})

	if err := c.Visit("https://www.yogelfiber.com/products.html"); err != nil {
		return err
	}
	return errors.Join(arrSlice...)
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

func (p *Parser) detailParser() error {

	products, err := p.ProductRepository.List()
	if err != nil {
		return err
	}

	var arrSlice []error

	for _, product := range products {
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
					imageTitle := "image_" + strconv.Itoa(imageCount)
					if err := p.createProductImage(s, "href", imageTitle, product.ID, domain.PreviewImageType); err != nil {
						arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))

					}

				case s.Is(".desc img"):
					imageCount++
					imageTitle := "image_" + strconv.Itoa(imageCount)
					if err := p.createProductImage(s, "href", imageTitle, product.ID, domain.DescriptionImageType); err != nil {
						arrSlice = append(arrSlice, err)
					}

				case s.Is(".float-right table"):
					tableTitle := "pay_information_table"
					if err := p.CreateProductTable(s, tableTitle, product.ID, domain.InformationTableType); err != nil {
						arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))
					}

				case s.Is(".detail-title"):
					detail := s.NextAllFiltered("table").First()
					if !detail.Is("table") {
						return
					}

					tableTitle := "product_details_table"
					if err := p.CreateProductTable(detail, tableTitle, product.ID, domain.DetailsTableType); err != nil {
						arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))
					}

				case s.Is(".desc table"):
					descriptionTableCount++
					tableTitle := "desc_table_" + strconv.Itoa(descriptionTableCount)
					text += "{" + tableTitle + "}<br>"
					if err := p.CreateProductTable(s, tableTitle, product.ID, domain.DescriptionTableType); err != nil {
						arrSlice = append(arrSlice, fmt.Errorf("product %d (%s): %w", product.ID, product.Url, err))
					}

				case s.Is(".desc div"), s.Is(".desc p"), s.Is(".desc ol"), s.Is(".desc ul"):
					text += p.UpdateProductDesc(s)
				}
			})
		})

		if err := c.Visit(product.Url); err != nil {
			arrSlice = append(arrSlice, err)
			continue
		}

		product.OriginalText = &text

		if _, err := p.ProductRepository.Update(&product); err != nil {
			arrSlice = append(arrSlice, err)
		}
	}

	return errors.Join(arrSlice...)
}

func (p *Parser) UpdateProductDesc(s *goquery.Selection) string {
	var text string
	switch {
	case s.Is(".desc div"):
		if s.Find("p").Length() > 0 || s.Find("div").Length() > 0 {
			return ""
		}
		content := strings.TrimSpace(s.Text())
		if content == "" || content == "\u00a0" {
			return ""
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
	}

	return text

}

func (p *Parser) CreateProductTable(s *goquery.Selection, title string, productId uint, tableType domain.TableType) error {
	tableBody, err := s.Html()
	if err != nil {
		return err
	}

	table := "<table>" + tableBody + "</table>"
	descriptionTable := domain.NewProductTable(title, table, productId, tableType)
	_, err = p.ProductInnerTableRepository.Create(descriptionTable)
	if err != nil {
		return err
	}
	return nil

}

func (p *Parser) createProductImage(s *goquery.Selection, atr string, title string, productId uint, imageType domain.ImageType) error {

	url, ok := s.Attr(atr)
	if !ok {
		return fmt.Errorf("image url not found: attribute %q", atr)
	}

	fullUrl := p.Config.ParseSite + url
	image := domain.NewProductImage(title, fullUrl, productId, imageType)
	if _, err := p.ProductImageRepository.Create(image); err != nil {
		return err
	}

	return nil
}
