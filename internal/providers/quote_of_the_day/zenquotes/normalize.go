package zenquotes

import (
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	"github.com/robtcallahan/hcc/pkg/zenquotes"
)

func normalizeResponse(raw *zenquotes.Response) (*quote_of_the_day.Quote, error) {
	quote := &quote_of_the_day.Quote{
		Quoted: raw.Quote,
		Author: raw.Author,
		Image:  raw.ImageBytes,
	}
	return quote, nil
}
