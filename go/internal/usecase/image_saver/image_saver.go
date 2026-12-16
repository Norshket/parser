package image_saver

import (
	"context"
	"fmt"
	"net/http"
	"parser/internal/domain"
	"parser/internal/infrastructure/postgers"
	"parser/pkg/dir_worker"
	"parser/pkg/file_worker"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

type ImageSaverDeps struct {
	ProductImageRepository *postgers.ProductImageRepository
}

type ImageSaver struct {
	ProductImageRepository *postgers.ProductImageRepository
}

func NewImageSaver(deps ImageSaverDeps) *ImageSaver {
	return &ImageSaver{
		ProductImageRepository: deps.ProductImageRepository,
	}
}

func (s *ImageSaver) CreateImages() error {
	productImages, err := s.ProductImageRepository.List()
	if err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(8)

	for _, img := range productImages {
		g.Go(func() error {
			if err := downloadImage(ctx, img); err != nil {
				return err
			}
			return nil
		})
	}
	return g.Wait()
}

func downloadImage(ctx context.Context, productImage domain.ProductImage) error {

	client := getClient()

	req, err := makeRequest(ctx, productImage.Url)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", productImage.Url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status %d for %s", resp.StatusCode, productImage.Url)
	}

	imageDir := "prev"
	if productImage.ImageType == domain.DescriptionImageType {
		imageDir = "desc"
	}

	dirPath := filepath.Join("product_carts", strconv.Itoa(int(productImage.ProductId)), imageDir)

	dirName, err := dir_worker.Make(dirPath)

	if err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	outPath := getFilePath(productImage, dirName)
	if err = file_worker.CreateFile(outPath, resp.Body); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	println(productImage.ID, productImage.Url)
	return nil
}

func getClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}
}

func getFilePath(productImage domain.ProductImage, dirName string) string {
	ext := strings.TrimPrefix(path.Ext(productImage.Url), ".")
	return filepath.Join(dirName, strconv.Itoa(int(productImage.ID))+"."+ext)
}

func makeRequest(ctx context.Context, url string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")

	return req, nil
}
