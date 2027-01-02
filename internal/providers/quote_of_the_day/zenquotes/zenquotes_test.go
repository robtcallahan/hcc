package zenquotes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	zenquotesclient "github.com/robtcallahan/hcc/pkg/zenquotes"
)

func TestNormalizeResponse(t *testing.T) {
	raw := &zenquotesclient.Response{Quote: "Test quote", Author: "Test author", ImageBytes: []byte{1, 2, 3}}
	want := &quote_of_the_day.Quote{Quoted: "Test quote", Author: "Test author", Image: []byte{1, 2, 3}}
	if got := normalizeResponse(raw); !reflect.DeepEqual(got, want) {
		t.Errorf("normalizeResponse = %+v; want %+v", got, want)
	}
}

func TestProviderGetQuoteOfTheDay(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/image" {
					w.Write([]byte{1, 2, 3})
					return
				}
				w.WriteHeader(status)
				if status == http.StatusOK {
					json.NewEncoder(w).Encode([]zenquotesclient.Response{{
						Quote: "Test quote", Author: "Test author", Image: "http://" + r.Host + "/image",
					}})
				}
			}))
			defer server.Close()
			p := &Provider{client: zenquotesclient.New(server.URL + "/today")}
			got, err := p.GetQuoteOfTheDay(context.Background())
			if status != http.StatusOK {
				if got != nil || err == nil || !strings.Contains(err.Error(), "HTTP 503") {
					t.Fatalf("GetQuoteOfTheDay = %v, %v; want HTTP error", got, err)
				}
				return
			}
			want := &quote_of_the_day.Quote{Quoted: "Test quote", Author: "Test author", Image: []byte{1, 2, 3}}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("GetQuoteOfTheDay = %+v, %v; want %+v", got, err, want)
			}
		})
	}
}
