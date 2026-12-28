package main

import (
	"context"
	"fmt"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/news"
	"github.com/robtcallahan/hcc/internal/providers/news/rss"
)

func main() {
	ctx := context.Background()
	newsProvider := rss.New()
	service := news.NewService(newsProvider)
	articles, err := service.GetNews(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	//for _, article := range news {
	//	fmt.Printf("%s - %s\n", article.Author, article.Title)
	//}

	article := articles[0]

	fmt.Printf("ID:          %s\n", article.ID)
	fmt.Printf("Title:       %s\n", article.Title)
	fmt.Printf("Author:      %s\n", article.Author)
	fmt.Printf("Source:      %s\n", article.Source)
	fmt.Printf("Published:   %s\n", article.PublishedAt.Format(time.RFC1123))
	fmt.Printf("URL:         %s\n", article.URL)
	fmt.Printf("Categories:  %v\n", article.Categories)
	fmt.Printf("Description: %s\n", article.Description)

	for _, image := range article.Images {
		fmt.Printf("Image (%dpx): %s\n", image.Width, image.URL)
	}
}
