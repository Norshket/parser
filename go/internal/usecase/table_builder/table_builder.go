package table_builder

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/xuri/excelize/v2"

	"parser/internal/domain"
	"parser/internal/infrastructure/postgers"
	"parser/pkg/dir_worker"
)

type TableBuilderDeps struct {
	ProductInnerTableRepository *postgers.ProductInnerTableRepository
}

type TableBuilder struct {
	ProductInnerTableRepository *postgers.ProductInnerTableRepository
}

func NewTableBuilder(deps TableBuilderDeps) *TableBuilder {
	return &TableBuilder{
		ProductInnerTableRepository: deps.ProductInnerTableRepository,
	}
}

func (b *TableBuilder) Build() error {
	productTables, err := b.ProductInnerTableRepository.List()
	if err != nil {
		return err
	}

	var arrSlice []error

	for _, table := range productTables {
		dirPath := filepath.Join("product_carts", strconv.Itoa(int(table.ProductId)))
		dirName, err := dir_worker.Make(dirPath)
		if err != nil {
			arrSlice = append(arrSlice, err)
			continue
		}
		if err := b.buildTable(dirName, table); err != nil {
			arrSlice = append(arrSlice, err)
			continue
		}
	}
	return errors.Join(arrSlice...)
}

func (b *TableBuilder) buildTable(path string, table domain.ProductTable) error {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(table.Value))

	f := excelize.NewFile()
	sheet := "Sheet1"

	occupied := make(map[string]bool)

	rowIdx := 1

	var arrSlice []error
	doc.Find("table tr").Each(func(i int, s *goquery.Selection) {
		colIdx := 1

		s.Find("th, td").Each(func(j int, cell *goquery.Selection) {
			for occupied[fmt.Sprintf("%d-%d", rowIdx, colIdx)] {
				colIdx++
			}

			text := strings.TrimSpace(cell.Text())
			text = strings.Join(strings.Fields(text), " ")

			colspan := 1
			rowspan := 1
			if v, ok := cell.Attr("colspan"); ok {
				colspan, _ = strconv.Atoi(v)
			}
			if v, ok := cell.Attr("rowspan"); ok {
				rowspan, _ = strconv.Atoi(v)
			}

			startCell, _ := excelize.CoordinatesToCellName(colIdx, rowIdx)
			endCell, _ := excelize.CoordinatesToCellName(colIdx+colspan-1, rowIdx+rowspan-1)

			// Записываем текст в начальную ячейку
			if err := f.SetCellValue(sheet, startCell, text); err != nil {
				arrSlice = append(arrSlice, err)
			}

			// Если есть объединение — сливаем ячейки
			if colspan > 1 || rowspan > 1 {
				if err := f.MergeCell(sheet, startCell, endCell); err != nil {
					arrSlice = append(arrSlice, err)
				}
			}

			// Помечаем занятые ячейки
			for r := 0; r < rowspan; r++ {
				for c := 0; c < colspan; c++ {
					occupied[fmt.Sprintf("%d-%d", rowIdx+r, colIdx+c)] = true
				}
			}

			colIdx += colspan
		})

		rowIdx++
	})

	title := strings.Trim(table.Title, "{}")
	filePath := filepath.Join(path, title+".xlsx")

	if err := f.SaveAs(filePath); err != nil {
		return err
	}
	fmt.Println("Готово! Файл table.xlsx создан.")

	return errors.Join(arrSlice...)
}
