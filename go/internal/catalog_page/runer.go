package catalog_page

import (
	"fmt"
	"parser/configs"
	"parser/internal/product"
	"regexp"

	"github.com/gocolly/colly/v2"
	"github.com/sirupsen/logrus"
)

type CatalogRunerDeps struct {
	CatalogPageRepository *CatalogPageRepository
	ProductRepository     *product.ProductRepository
	Config                *configs.Config
}

type CatalogRuner struct {
	CatalogPageRepository *CatalogPageRepository
	ProductRepository     *product.ProductRepository
	Config                *configs.Config
}

func NewCatalogRuner(deps CatalogRunerDeps) *CatalogRuner {
	return &CatalogRuner{
		CatalogPageRepository: deps.CatalogPageRepository,
		ProductRepository:     deps.ProductRepository,
		Config:                deps.Config,
	}
}

func (r *CatalogRuner) RunPages() {

	c := colly.NewCollector(
		colly.URLFilters(
			regexp.MustCompile(`^https://www\.yogelfiber\.com/products(-p\d+)?\.html$`),
		),
	)

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Attr("href")

		c.Visit(e.Request.AbsoluteURL(link))
	})

	c.OnRequest(func(req *colly.Request) {
		catalogPage := NewCatalogPage(req.URL.String())
		r.CatalogPageRepository.Create(catalogPage)

		fmt.Println("Visiting", req.URL.String())
	})

	c.Visit("https://www.yogelfiber.com/products.html")
}

func (r *CatalogRuner) RunPage() {
	pages, err := r.CatalogPageRepository.List()
	if err != nil {
		logrus.Error(err)
		return
	}

	for _, page := range pages {
		c := colly.NewCollector()

		c.OnHTML(".item.fn-clear .item-title a", func(e *colly.HTMLElement) {
			link := e.Attr("href")
			title := e.Text

			fmt.Println(r.Config.ParseSite + link)

			product := product.NewProduct(title, r.Config.ParseSite+link, page.ID)
			r.ProductRepository.Create(product)
		})

		c.Visit(page.Url)
	}
}
