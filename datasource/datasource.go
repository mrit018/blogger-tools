package datasource

import "context"

// PostData represents data ready to publish as a Blogger post.
type PostData struct {
	Title   string
	Content string // HTML content
	Labels  []string
}

// DataSource is the interface for fetching data from external systems.
// Implement this to connect to any source (database, REST API, file, etc.).
type DataSource interface {
	// Name returns a human-readable name for this data source.
	Name() string

	// Fetch retrieves posts to publish. Return empty slice if no new data.
	Fetch(ctx context.Context) ([]PostData, error)
}

// registry holds all registered data sources.
var registry = map[string]DataSource{}

// Register adds a data source. Call from init() in your source file.
func Register(name string, ds DataSource) {
	registry[name] = ds
}

// Get returns a registered data source by name.
func Get(name string) DataSource {
	return registry[name]
}

// List returns all registered data source names.
func List() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	return names
}
