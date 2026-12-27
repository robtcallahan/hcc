package zenquotes

type Response struct {
	Quote          string `json:"q"`
	Author         string `json:"a"`
	Image          string `json:"i"`
	ImageBytes     []byte
	CharacterCount int    `json:"c"`
	QuoteHTML      string `json:"h"`
}
