package product_image

import (
	"parser/configs"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/sirupsen/logrus"
)

type ProductImageService struct {
	ProductImageRepository *ProductImageRepository
	Config                 *configs.Config
}

type ProductImageServiceDeps struct {
	ProductImageRepository *ProductImageRepository
	Config                 *configs.Config
}

func NewProductImageService(deps ProductImageServiceDeps) *ProductImageService {
	return &ProductImageService{
		ProductImageRepository: deps.ProductImageRepository,
		Config:                 deps.Config,
	}
}

func (ps *ProductImageService) SaveImageForAtr(atr string, s *goquery.Selection, imageTitle string, productId uint, imageType int) {

	url, ok := s.Attr(atr)

	if !ok {
		logrus.Error("IMAGE URL Not fount", atr)
		return
	}

	fullUrl := strings.Join([]string{ps.Config.ParseSite, url}, "")

	image := NewProductImage(imageTitle, fullUrl, productId, imageType)
	_, err := ps.ProductImageRepository.Create(image)
	if err != nil {
		logrus.Error(err)
		return
	}

}
