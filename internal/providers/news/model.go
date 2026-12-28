package news

import "time"

type Article struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	Categories  []string  `json:"categories"`
	PublishedAt time.Time `json:"publishedAt"`
	Author      string    `json:"author"`
	Images      []Image   `json:"images"`
	Source      string    `json:"source"`
}

type Image struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}
