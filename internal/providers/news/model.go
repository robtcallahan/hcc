package news

import "time"

type Article struct {
	ID          string
	Title       string
	URL         string
	Description string
	Categories  []string
	PublishedAt time.Time
	Author      string
	ImageURL    string
	ImageCredit string
	Source      string
}
