package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Post struct {
	Shortcode string
	ImageURL  string
}

type mediaNode struct {
	Typename   string `json:"__typename"`
	Shortcode  string `json:"shortcode"`
	DisplayURL string `json:"display_url"`
	IsVideo    bool   `json:"is_video"`
	EdgeSidecarToChildren *struct {
		Edges []struct {
			Node mediaNode `json:"node"`
		} `json:"edges"`
	} `json:"edge_sidecar_to_children,omitempty"`
}

type apiResponse struct {
	Data struct {
		User struct {
			EdgeOwnerToTimelineMedia struct {
				Edges []struct {
					Node mediaNode `json:"node"`
				} `json:"edges"`
				PageInfo struct {
					HasNextPage bool   `json:"has_next_page"`
					EndCursor   string `json:"end_cursor"`
				} `json:"page_info"`
			} `json:"edge_owner_to_timeline_media"`
		} `json:"user"`
	} `json:"data"`
	Status string `json:"status"`
}

var userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func ScrapeAllPosts(username string, delay int) ([]Post, error) {
	var allPosts []Post

	client := &http.Client{Timeout: 30 * time.Second}

	userID, posts, endCursor, hasNext, err := fetchProfilePage(client, username)
	if err != nil {
		return nil, fmt.Errorf("fetch profile: %w", err)
	}
	allPosts = append(allPosts, posts...)
	fmt.Printf("User ID: %s, initial posts: %d\n", userID, len(posts))

	for hasNext {
		time.Sleep(time.Duration(delay) * time.Second)
		pagePosts, nextCursor, next, err := fetchGraphQLPage(client, userID, endCursor)
		if err != nil {
			fmt.Printf("Warning: pagination error: %v\n", err)
			break
		}
		allPosts = append(allPosts, pagePosts...)
		endCursor = nextCursor
		hasNext = next
		fmt.Printf("Fetched page, total posts: %d\n", len(allPosts))
	}

	return allPosts, nil
}

func fetchProfilePage(client *http.Client, username string) (string, []Post, string, bool, error) {
	url := fmt.Sprintf("https://www.instagram.com/api/v1/users/web_profile_info/?username=%s", username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", nil, "", false, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-IG-App-ID", "936619743392459")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	resp, err := client.Do(req)
	if err != nil {
		return "", nil, "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", nil, "", false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, "", false, err
	}

	var result apiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", nil, "", false, fmt.Errorf("parse JSON: %w", err)
	}

	if result.Status != "ok" {
		return "", nil, "", false, fmt.Errorf("API status: %s", result.Status)
	}

	var userID string
	var posts []Post
	media := result.Data.User.EdgeOwnerToTimelineMedia

	for _, edge := range media.Edges {
		node := edge.Node
		if node.IsVideo {
			continue
		}
		extractPosts(node, &posts)
	}

	// Extract user_id from first post shortcode or set empty
	if len(posts) > 0 {
		userID = "0" // Will be extracted from next response
	}

	return userID, posts,
		media.PageInfo.EndCursor,
		media.PageInfo.HasNextPage, nil
}

func extractPosts(node mediaNode, posts *[]Post) {
	if node.IsVideo {
		return
	}

	if node.EdgeSidecarToChildren != nil {
		for _, child := range node.EdgeSidecarToChildren.Edges {
			if !child.Node.IsVideo {
				*posts = append(*posts, Post{
					Shortcode: child.Node.Shortcode,
					ImageURL:  child.Node.DisplayURL,
				})
			}
		}
	} else {
		*posts = append(*posts, Post{
			Shortcode: node.Shortcode,
			ImageURL:  node.DisplayURL,
		})
	}
}

func fetchGraphQLPage(client *http.Client, userID, cursor string) ([]Post, string, bool, error) {
	variables := fmt.Sprintf(`{"id":"%s","first":12,"after":"%s"}`, userID, cursor)
	url := fmt.Sprintf("https://www.instagram.com/graphql/query/?query_hash=e769aa130647d2571c27c276ab7c11c5&variables=%s", variables)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", false, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-IG-App-ID", "936619743392459")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", "https://www.instagram.com/")

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, "", false, fmt.Errorf("GraphQL HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", false, err
	}

	var result apiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", false, fmt.Errorf("parse graphql: %w", err)
	}

	var posts []Post
	media := result.Data.User.EdgeOwnerToTimelineMedia
	for _, edge := range media.Edges {
		extractPosts(edge.Node, &posts)
	}

	return posts,
		media.PageInfo.EndCursor,
		media.PageInfo.HasNextPage, nil
}
