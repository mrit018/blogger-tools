package datasource

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func init() {
	Register("sheets", &GoogleSheetsSource{})
}

// GoogleSheetsSource reads data from a Google Sheet and creates posts.
//
// Configuration (environment variables):
//
//	SHEET_ID           — required, the Google Sheet ID (from sheet URL)
//	SHEET_RANGE        — required, e.g. "Sheet1!A:D"
//	SHEET_SA_KEY       — optional, path to Service Account key (default: service-account.json)
//	SHEET_TITLE_COL    — optional, column index for title (default: 0)
//	SHEET_CONTENT_COL  — optional, column index for content (default: 1)
//	SHEET_LABELS_COL   — optional, column index for comma-separated labels (default: 2)
//
// The first row is treated as header and skipped.
type GoogleSheetsSource struct{}

func (s *GoogleSheetsSource) Name() string { return "Google Sheets" }

func (s *GoogleSheetsSource) Fetch(ctx context.Context) ([]PostData, error) {
	sheetID := os.Getenv("SHEET_ID")
	sheetRange := os.Getenv("SHEET_RANGE")
	if sheetID == "" || sheetRange == "" {
		return nil, fmt.Errorf("SHEET_ID and SHEET_RANGE must be set")
	}

	saKey := os.Getenv("SHEET_SA_KEY")
	if saKey == "" {
		saKey = "service-account.json"
	}

	svc, err := sheets.NewService(ctx, option.WithCredentialsFile(saKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Sheets service: %w", err)
	}

	resp, err := svc.Spreadsheets.Values.Get(sheetID, sheetRange).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to read sheet: %w", err)
	}

	if len(resp.Values) < 2 {
		fmt.Println("Sheet has fewer than 2 rows (header + data). Nothing to post.")
		return nil, nil
	}

	// Parse column config
	titleCol := getEnvInt("SHEET_TITLE_COL", 0)
	contentCol := getEnvInt("SHEET_CONTENT_COL", 1)
	labelsCol := getEnvInt("SHEET_LABELS_COL", 2)

	// Skip header row (row 0), process data rows
	var posts []PostData
	for _, row := range resp.Values[1:] {
		title := cellValue(row, titleCol)
		content := cellValue(row, contentCol)
		if title == "" || content == "" {
			continue
		}
		labels := strings.Split(cellValue(row, labelsCol), ",")
		// Trim spaces from labels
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

func cellValue(row []any, col int) string {
	if col < len(row) {
		if s, ok := row[col].(string); ok {
			return strings.TrimSpace(s)
		}
		// Handle numeric values that Sheets returns as floats
		if f, ok := row[col].(float64); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	}
	return ""
}

func getEnvInt(key string, defaultVal int) int {
	s := os.Getenv(key)
	if s == "" {
		return defaultVal
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return defaultVal
}
