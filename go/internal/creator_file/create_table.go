package creator_file

import (
	"fmt"
	"parser/internal/product_inner_table"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
)

func CreateTable(path string, table product_inner_table.ProductInnerTable) {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(table.Value))

	f := excelize.NewFile()
	sheet := "Sheet1"

	occupied := make(map[string]bool)

	rowIdx := 1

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
				logrus.Error(err.Error())
			}

			// Если есть объединение — сливаем ячейки
			if colspan > 1 || rowspan > 1 {
				if err := f.MergeCell(sheet, startCell, endCell); err != nil {
					logrus.Error(err.Error())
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
		fmt.Println("Ошибка сохранения:", err)
	}
	fmt.Println("Готово! Файл table.xlsx создан.")
}
