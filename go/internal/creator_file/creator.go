package creator_file

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"parser/internal/product"
	"parser/internal/product_image"
	"parser/internal/product_inner_table"
	"parser/pkg/formater"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
)

type CreatorDeps struct {
	ProductRepository           *product.ProductRepository
	ProductImageRepository      *product_image.ProductImageRepository
	ProductInnerTableRepository *product_inner_table.ProductInnerTableRepository
}

type Creator struct {
	ProductRepository           *product.ProductRepository
	ProductImageRepository      *product_image.ProductImageRepository
	ProductInnerTableRepository *product_inner_table.ProductInnerTableRepository
}

func NewCreator(deps CreatorDeps) *Creator {
	return &Creator{
		ProductRepository:           deps.ProductRepository,
		ProductImageRepository:      deps.ProductImageRepository,
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
	}
}

func (creator *Creator) CreateDescriptionFile() error {

	path := filepath.Join("prompts", "format_prompt.md")

	prompt, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Ошибка при чтении файла: %v", err)
	}

	products, err := creator.ProductRepository.List()
	if err != nil {
		logrus.Error(err)
		return err
	}

	for _, product := range products {
		dirName, err := creator.createDirectory(strconv.Itoa(int(product.ID)))
		if err != nil {
			logrus.Error(err)
			return err
		}

		path := filepath.Join(dirName, "desc.txt")
		file, err := os.Create(path)
		if err != nil {
			logrus.Error(err)
			return err
		}

		formatedText, err := formater.Format(string(prompt), *product.TranslateText)

		if err != nil {
			logrus.Error(err)
			return err
		}
		_, err = file.Write([]byte(formatedText))

		if err != nil {
			return err
		}

		fmt.Println("Done.", product.ID)

		creator.formatText(*product.TranslateText)

		err = file.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

func (creator *Creator) CreateTable(name string) string {
	path := "asd"
	return path
}

func (creator *Creator) CreateImage() error {
	productImages, err := creator.ProductImageRepository.List()
	if err != nil {
		logrus.Error(err)
		//return err
	}

	client := &http.Client{
		Timeout: 120 * time.Second, // было 30
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	err = creator.downloadAll(context.Background(), client, productImages)

	if err != nil {
		logrus.Error(err)
		//return err
	}

	return nil
}

func (creator *Creator) downloadAll(ctx context.Context, client *http.Client, productImages []product_image.ProductImage) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8) // не больше 8 одновременных загрузок

	for _, img := range productImages {
		g.Go(func() error {
			if err := creator.downloadOne(ctx, client, img); err != nil {
				logrus.Error(err.Error())
				//return err
			}
			return nil
		})
	}
	return g.Wait()
}

func (creator *Creator) downloadOne(ctx context.Context, client *http.Client, productImage product_image.ProductImage) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, productImage.Url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", productImage.Url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status %d for %s", resp.StatusCode, productImage.Url)
	}

	ext := strings.TrimPrefix(path.Ext(productImage.Url), ".")
	imageDir := "prev"
	if productImage.ImageType == 2 {
		imageDir = "desc"
	}

	dirName, err := creator.createDirectory(
		filepath.Join(strconv.Itoa(int(productImage.ProductId)), imageDir),
	)
	if err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	outPath := filepath.Join(dirName, strconv.Itoa(int(productImage.ID))+"."+ext)
	out, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", outPath, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("copy %s: %w", outPath, err)
	}

	println(productImage.ID, productImage.Url)
	return nil
}

func (creator *Creator) formatText(text string) string {

	//qwen2.5:7b

	return ""
}

func (creator *Creator) createDirectory(name string) (string, error) {

	path := filepath.Join("product_carts", name)

	exist, err := dirExists(path)
	if err != nil {
		return "", err
	}
	if exist {
		return path, nil
	}

	err = os.Mkdir(path, 0755)
	if err != nil {
		return "", err
	}

	return path, nil
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)

	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
