package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"

	"blogger-tool/bloggerapi"
	"blogger-tool/datasource"
	"blogger-tool/oauth"
	"golang.org/x/oauth2"
	"google.golang.org/api/blogger/v3"
)

func main() {
	var (
		blogURL    string
		credFile   string
		tokenFile  string
		saFile     string
		action     string
		sourceName string
		port       int
		maxResults int
	)

	flag.StringVar(&blogURL, "blog-url", "https://ssjkanplus.blogspot.com", "Blogger blog URL")
	flag.StringVar(&credFile, "credentials", "credentials.json", "Path to OAuth 2.0 credentials file")
	flag.StringVar(&tokenFile, "token", "token.json", "Path to OAuth 2.0 token file")
	flag.StringVar(&saFile, "sa", "service-account.json", "Path to Service Account JSON key")
	flag.StringVar(&action, "action", "list", "Action: list, create, or post")
	flag.StringVar(&sourceName, "source", "example", "Data source name (used with -action post)")
	flag.IntVar(&port, "port", 8090, "Localhost port for OAuth loopback redirect")
	flag.IntVar(&maxResults, "limit", 10, "Max posts to list (used with -action list)")
	flag.Parse()

	if action != "list" && action != "create" && action != "post" {
		log.Fatalf("Unknown action: %q (use 'list', 'create', or 'post')", action)
	}

	ctx := context.Background()

	var httpClient *http.Client
	var srv *blogger.Service

	// Check if Service Account file exists and is valid
	if oauth.IsServiceAccount(saFile) {
		fmt.Println("Using Service Account authentication...")
		client, err := oauth.ServiceAccountClient(ctx, saFile)
		if err != nil {
			log.Fatalf("Service Account auth failed: %v", err)
		}
		httpClient = client
	} else {
		// Fall back to OAuth 2.0 Web Client flow
		if saFile == "service-account.json" {
			// default path didn't exist — try credentials.json
		}
		config, err := oauth.ConfigFromFile(credFile)
		if err != nil {
			log.Fatalf("Failed to load credentials: %v", err)
		}
		config.RedirectURL = fmt.Sprintf("http://localhost:%d/oauth2callback", port)

		token, err := oauth.TokenFromFile(tokenFile)
		if err != nil {
			log.Fatalf("Failed to read token file: %v", err)
		}
		if token == nil {
			fmt.Println("No saved token found. Starting OAuth authorization...")
			token, err = oauth.GetTokenFromWeb(config, port)
			if err != nil {
				log.Fatalf("Authorization failed: %v", err)
			}
			if err := oauth.SaveToken(tokenFile, token); err != nil {
				log.Printf("Warning: could not save token: %v", err)
			}
			fmt.Println("Token saved.")
		}

		tokenSource := config.TokenSource(ctx, token)
		httpClient = oauth2.NewClient(ctx, tokenSource)

		defer func() {
			if currentToken, err := tokenSource.Token(); err == nil {
				if err := oauth.SaveToken(tokenFile, currentToken); err != nil {
					log.Printf("Warning: could not save refreshed token: %v", err)
				}
			}
		}()
	}

	srv, err := blogger.New(httpClient)
	if err != nil {
		log.Fatalf("Failed to create Blogger service: %v", err)
	}

	// Auto-discover blog ID
	fmt.Printf("Discovering blog ID for: %s\n", blogURL)
	blogID, err := bloggerapi.DiscoverBlogID(srv, blogURL)
	if err != nil {
		log.Fatalf("Blog discovery failed: %v", err)
	}
	fmt.Printf("Blog ID: %s\n\n", blogID)

	// Execute action
	switch action {
	case "list":
		if err := bloggerapi.ListPosts(srv, blogID, int64(maxResults)); err != nil {
			log.Fatalf("List posts failed: %v", err)
		}
	case "create":
		if err := bloggerapi.CreatePost(srv, blogID); err != nil {
			log.Fatalf("Create post failed: %v", err)
		}
	case "post":
		ds := datasource.Get(sourceName)
		if ds == nil {
			log.Fatalf("Unknown data source: %q (available: %v)", sourceName, datasource.List())
		}
		fmt.Printf("Using data source: %s\n", ds.Name())
		posts, err := ds.Fetch(ctx)
		if err != nil {
			log.Fatalf("Data source fetch failed: %v", err)
		}
		if len(posts) == 0 {
			fmt.Println("No posts to publish.")
			return
		}
		for _, p := range posts {
			created, err := bloggerapi.PublishPost(srv, blogID, p.Title, p.Content, p.Labels)
			if err != nil {
				log.Printf("Failed to publish %q: %v", p.Title, err)
				continue
			}
			fmt.Printf("Published: %s → %s\n", created.Title, created.Url)
		}
	}
}
