//go:build sql

package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

func init() {
	Register("sql", &SQLSource{})
}

// SQLSource queries a database (MySQL/PostgreSQL) and creates posts from rows.
//
// Configuration (environment variables):
//
//	SQL_DSN        — required, connection string
//	               MySQL:    user:pass@tcp(host:3306)/dbname?parseTime=true
//	               Postgres: postgres://user:pass@host:5432/dbname
//	SQL_DRIVER     — required: "mysql" or "postgres"
//	SQL_QUERY      — required, SQL query (returns title, content, labels columns)
//	SQL_TITLE_COL  — column name for title (default: "title")
//	SQL_CONTENT_COL— column name for HTML content (default: "content")
//	SQL_LABELS_COL — column name for comma-separated labels (default: "labels")
//
// Example query for HOSxP:
//
//	SELECT
//	  CONCAT('รายงาน OPD รายวัน — ', date_format(vstdte,'%d-%m-%Y')) AS title,
//	  CONCAT('<p>วันที่ ', date_format(vstdte,'%d-%m-%Y'), '</p>',
//	        '<p>คนไข้ทั้งหมด: ', COUNT(*), ' คน</p>') AS content,
//	  'HOSxP,OPD' AS labels
//	FROM ovist
//	WHERE vstdte = CURDATE()
type SQLSource struct{}

func (s *SQLSource) Name() string { return "SQL Database" }

func (s *SQLSource) Fetch(ctx context.Context) ([]PostData, error) {
	dsn := os.Getenv("SQL_DSN")
	driver := os.Getenv("SQL_DRIVER")
	query := os.Getenv("SQL_QUERY")

	if dsn == "" || driver == "" || query == "" {
		return nil, fmt.Errorf("SQL_DSN, SQL_DRIVER, and SQL_QUERY must be set")
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	titleCol := getEnvCol("SQL_TITLE_COL", "title", cols)
	contentCol := getEnvCol("SQL_CONTENT_COL", "content", cols)
	labelsCol := getEnvCol("SQL_LABELS_COL", "labels", cols)

	var posts []PostData
	for rows.Next() {
		values := make([]any, len(cols))
		valuePtrs := make([]any, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}

		title := colStr(values, titleCol)
		content := colStr(values, contentCol)
		if title == "" || content == "" {
			continue
		}

		labels := strings.Split(colStr(values, labelsCol), ",")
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

	return posts, rows.Err()
}

func getEnvCol(key, defaultName string, cols []string) int {
	if name := os.Getenv(key); name != "" {
		for i, c := range cols {
			if c == name {
				return i
			}
		}
	}
	for i, c := range cols {
		if c == defaultName {
			return i
		}
	}
	return 0
}

func colStr(values []any, col int) string {
	if col < len(values) && values[col] != nil {
		if s, ok := values[col].(string); ok {
			return s
		}
		if b, ok := values[col].([]byte); ok {
			return string(b)
		}
		return fmt.Sprintf("%v", values[col])
	}
	return ""
}
