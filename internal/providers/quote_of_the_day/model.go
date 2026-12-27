package quote_of_the_day

type Quote struct {
	Quoted string `json:"quoted"`
	Author string `json:"author"`
	Image  []byte `json:"image"`
}
