//go:build excel

package datasource

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func init() {
	Register("excel", &ExcelSource{})
}

// ExcelSource reads data from an Excel (.xlsx) file and creates posts.
//
// Configuration (environment variables):
//
//	EXCEL_PATH       — required, path to .xlsx file
//	EXCEL_SHEET      — sheet name (default: "Sheet1")
//	EXCEL_TITLE_COL  — column index for title (default: 0, A=0, B=1, ...)
//	EXCEL_CONTENT_COL— column index for content (default: 1)
//	EXCEL_LABELS_COL — column index for labels (default: 2)
//
// The first row is treated as header and skipped.
type ExcelSource struct{}

func (s *ExcelSource) Name() string { return "Excel File" }

func (s *ExcelSource) Fetch(ctx context.Context) ([]PostData, error) {
	path := os.Getenv("EXCEL_PATH")
	if path == "" {
		return nil, fmt.Errorf("EXCEL_PATH must be set")
	}
	sheet := os.Getenv("EXCEL_SHEET")
	if sheet == "" {
		sheet = "Sheet1"
	}

	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to read sheet %q: %w", sheet, err)
	}
	if len(rows) < 2 {
		fmt.Println("Excel file has < 2 rows. Nothing to post.")
		return nil, nil
	}

	titleCol := getExcelEnvCol("EXCEL_TITLE_COL", 0)
	contentCol := getExcelEnvCol("EXCEL_CONTENT_COL", 1)
	labelsCol := getExcelEnvCol("EXCEL_LABELS_COL", 2)

	var posts []PostData
	for _, row := range rows[1:] {
		title := excelCell(row, titleCol)
		content := excelCell(row, contentCol)
		if title == "" || content == "" {
			continue
		}
		labels := strings.Split(excelCell(row, labelsCol), ",")
		for i := range labels {
			labels[i] = strings.TrimSpace(labels[i])
		}
		if len(labels) == 1 && labels[0] == "" {
			labels = nil
		}

		posts = append(posts, PostData{
			Title:   title,
			Content: content,
			Labels:  labels,
		})
	}

	return posts, nil
}

func excelCell(row []string, col int) string {
	if col < len(row) {
		return strings.TrimSpace(row[col])
	}
	return ""
}

func getExcelEnvCol(key string, defaultVal int) int {
	s := os.Getenv(key)
	if s == "" {
		return defaultVal
	}
	// Support both number and letter (A=0, B=1, ...)
	if len(s) == 1 && s[0] >= 'A' && s[0] <= 'Z' {
		return int(s[0] - 'A')
	}
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err == nil {
		return v
	}
	return defaultVal
}
