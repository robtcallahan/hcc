package rss

import (
	"log"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/news"
	rssclient "github.com/robtcallahan/hcc/pkg/rss"
)

func normalizeResponse(channel *rssclient.Channel) ([]news.Article, error) {
	articles := make([]news.Article, 0, len(channel.Items))

	for _, item := range channel.Items {
		article := news.Article{
			ID:          item.GUID,
			Title:       item.Title,
			URL:         item.Link,
			Description: item.Description,
			Author:      item.Author,
			Source:      channel.Title,
		}

		publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
		if err != nil {
			log.Printf("rss: skipping article %q: invalid publication date: %v", item.Title, err)
			continue
		}
		article.PublishedAt = publishedAt

		cats := make([]string, 0, len(item.Categories))
		for _, category := range item.Categories {
			cat := category.Name
			cats = append(cats, cat)
		}
		article.Categories = cats

		media := make([]news.Image, 0, len(item.Media))
		for _, m := range item.Media {
			image := news.Image{
				URL:   m.URL,
				Width: m.Width,
			}
			media = append(media, image)
		}
		article.Images = media

		articles = append(articles, article)
	}
	return articles, nil
}
