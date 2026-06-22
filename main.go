package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	username := flag.String("user", "strato_nails", "Instagram username")
	output := flag.String("out", "./images", "Output directory")
	delay := flag.Int("delay", 2, "Delay between requests (seconds)")
	flag.Parse()

	if err := os.MkdirAll(*output, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output dir: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Target: https://www.instagram.com/%s/\n", *username)
	fmt.Printf("Output: %s\n", *output)

	posts, err := ScrapeAllPosts(*username, *delay)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scraping posts: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d posts\n", len(posts))

	downloaded := 0
	for i, post := range posts {
		err := DownloadImage(post.ImageURL, *output, post.Shortcode)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%d/%d] Failed %s: %v\n", i+1, len(posts), post.Shortcode, err)
			continue
		}
		downloaded++
		fmt.Printf("[%d/%d] Downloaded %s.jpg\n", i+1, len(posts), post.Shortcode)
	}

	fmt.Printf("\nDone! Downloaded %d/%d images\n", downloaded, len(posts))
}
