package bloggerapi

import (
	"fmt"
	"regexp"
	"strings"

	"google.golang.org/api/blogger/v3"
)

var htmlTagRx = regexp.MustCompile("<[^>]*>")

func stripHTML(s string) string {
	result := htmlTagRx.ReplaceAllString(s, "")
	result = strings.TrimSpace(result)
	return result
}

func DiscoverBlogID(srv *blogger.Service, blogURL string) (string, error) {
	call := srv.Blogs.GetByUrl(blogURL)
	blog, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("blog lookup failed for %s: %w", blogURL, err)
	}
	return blog.Id, nil
}

func ListPosts(srv *blogger.Service, blogID string, maxResults int64) error {
	call := srv.Posts.List(blogID)
	call.MaxResults(maxResults)
	call.FetchBodies(false)

	posts, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to list posts: %w", err)
	}

	if len(posts.Items) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	fmt.Printf("Found %d post(s):\n\n", len(posts.Items))
	for i, post := range posts.Items {
		fmt.Printf("--- Post %d ---\n", i+1)
		fmt.Printf("Title:     %s\n", post.Title)
		fmt.Printf("URL:       %s\n", post.Url)
		fmt.Printf("Published: %s\n", post.Published)
		fmt.Printf("Updated:   %s\n", post.Updated)
		fmt.Printf("Author:    %s\n", post.Author.DisplayName)
		fmt.Printf("Status:    %s\n", post.Status)
		if len(post.Labels) > 0 {
			fmt.Printf("Labels:    %s\n", strings.Join(post.Labels, ", "))
		}
		if post.Content != "" {
			content := stripHTML(post.Content)
			if len(content) > 200 {
				content = content[:200] + "..."
			}
			fmt.Printf("Preview:   %s\n", content)
		}
		fmt.Println()
	}
	return nil
}

func CreatePost(srv *blogger.Service, blogID string) error {
	title := "โพสต์แรกจาก Go Program — Blogger API v3"
	content := `<p>สวัสดีชาวโลก! นี่คือโพสต์ตัวอย่างที่สร้างโดยโปรแกรม Go ผ่าน <strong>Blogger API v3</strong></p>

<p>Golang (หรือ Go) เป็นภาษาโปรแกรมมิ่งที่พัฒนาโดย Google มีจุดเด่นด้านประสิทธิภาพและการทำงานพร้อมกัน (concurrency)</p>

<p>โพสต์นี้ถูกสร้างโดยอัตโนมัติผ่าน:</p>
<ul>
  <li>ภาษา: Go 1.25</li>
  <li>API: Blogger v3</li>
  <li>Auth: OAuth 2.0 (Loopback Redirect)</li>
  <li>Runtime: Podman Container</li>
</ul>

<p>Blogger API รองรับ REST + JSON สามารถใช้งานร่วมกับระบบอื่น ๆ ได้อย่างยืดหยุ่น</p>`

	created, err := PublishPost(srv, blogID, title, content, []string{"Go", "Golang", "Blogger API", "ทดสอบ"})
	if err != nil {
		return err
	}

	fmt.Println("Post created successfully!")
	fmt.Printf("Title: %s\n", created.Title)
	fmt.Printf("URL:   %s\n", created.Url)
	fmt.Printf("ID:    %s\n", created.Id)
	return nil
}

// PublishPost creates a blog post and returns the result. Used by both direct create and data source post.
func PublishPost(srv *blogger.Service, blogID, title, content string, labels []string) (*blogger.Post, error) {
	post := &blogger.Post{
		Kind:    "blogger#post",
		Title:   title,
		Content: content,
		Labels:  labels,
	}
	return srv.Posts.Insert(blogID, post).Do()
}
