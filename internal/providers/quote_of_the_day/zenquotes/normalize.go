package zenquotes

import (
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	zenquotesclient "github.com/robtcallahan/hcc/pkg/zenquotes"
)

func normalizeResponse(raw *zenquotesclient.Response) *quote_of_the_day.Quote {
	return &quote_of_the_day.Quote{
		Quoted: raw.Quote,
		Author: raw.Author,
		Image:  raw.ImageBytes,
	}
}
