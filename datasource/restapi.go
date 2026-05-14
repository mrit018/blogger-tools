package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func init() {
	Register("restapi", &RESTAPISource{})
}

// RESTAPISource fetches data from any JSON REST API endpoint.
//
// Configuration (environment variables):
//
//	REST_API_URL   — required, URL of the JSON API
//	REST_API_KEY   — optional, Bearer token for Authorization header
//	REST_QUERY     — optional, JSON query/filter (passed as request body or query)
//
// The API should return a JSON array or object with array field.
// Override parseResponse() for custom response formats.
type RESTAPISource struct{}

func (s *RESTAPISource) Name() string { return "REST API" }

func (s *RESTAPISource) Fetch(ctx context.Context) ([]PostData, error) {
	apiURL := os.Getenv("REST_API_URL")
	if apiURL == "" {
		return nil, fmt.Errorf("REST_API_URL not set")
	}
	apiKey := os.Getenv("REST_API_KEY")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Try to parse as array first, then as object with items field
	var items []map[string]any
	if err := json.Unmarshal(body, &items); err != nil {
		// Try object wrapper: { "data": [...], "items": [...], "results": [...] }
		var obj struct {
			Data    []map[string]any `json:"data"`
			Items   []map[string]any `json:"items"`
			Results []map[string]any `json:"results"`
		}
		if err2 := json.Unmarshal(body, &obj); err2 != nil {
			return nil, fmt.Errorf("cannot parse API response as JSON array or object: %w", err2)
		}
		items = obj.Data
		if len(items) == 0 {
			items = obj.Items
		}
		if len(items) == 0 {
			items = obj.Results
		}
	}

	// Convert each item to a post. Override formatPost() for custom formatting.
	var posts []PostData
	for i, item := range items {
		post := s.formatPost(item, i)
		if post != nil {
			posts = append(posts, *post)
		}
	}
	return posts, nil
}

// formatPost converts a JSON record into a PostData.
// Override this in a custom source for your specific API format.
func (s *RESTAPISource) formatPost(item map[string]any, index int) *PostData {
	title := fmt.Sprintf("รายงาน #%d", index+1)
	if t, ok := item["title"].(string); ok {
		title = t
	}

	content := "<ul>"
	for k, v := range item {
		content += fmt.Sprintf("<li><b>%s:</b> %v</li>", k, v)
	}
	content += "</ul>"

	var labels []string
	if l, ok := item["labels"].([]any); ok {
		for _, lab := range l {
			if s, ok := lab.(string); ok {
				labels = append(labels, s)
			}
		}
	}

	return &PostData{
		Title:   title,
		Content: content,
		Labels:  labels,
	}
}
