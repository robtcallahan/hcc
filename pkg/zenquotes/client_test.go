package zenquotes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestGetQuoteOfTheDay(t *testing.T) {
	image := []byte{137, 80, 78, 71}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s; want GET", r.Method)
		}
		switch r.URL.Path {
		case "/today":
			json.NewEncoder(w).Encode([]Response{{Quote: "Example", Author: "Author", Image: "http://" + r.Host + "/image", CharacterCount: 7, QuoteHTML: "<p>Example</p>"}})
		case "/image":
			w.Write(image)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	got, err := New(server.URL + "/today").GetQuoteOfTheDay(context.Background())
	want := &Response{Quote: "Example", Author: "Author", Image: server.URL + "/image", ImageBytes: image, CharacterCount: 7, QuoteHTML: "<p>Example</p>"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetQuoteOfTheDay = %+v, %v; want %+v", got, err, want)
	}
}

func TestGetQuoteOfTheDayErrors(t *testing.T) {
	for _, tc := range []struct {
		name        string
		quoteStatus int
		body        string
		imageStatus int
		wantErr     string
	}{
		{"quote HTTP error", 503, "", 200, "HTTP 503"},
		{"invalid JSON", 200, "{", 200, "decode quote"},
		{"empty array", 200, "[]", 200, "0 entries"},
		{"multiple quotes", 200, "[{},{}]", 200, "2 entries"},
		{"invalid image URL", 200, "[{\"i\":\"http://%invalid\"}]", 200, "create quote of the day image request"},
		{"image HTTP error", 200, "", 404, "HTTP 404"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/today":
					w.WriteHeader(tc.quoteStatus)
					if tc.name == "image HTTP error" {
						json.NewEncoder(w).Encode([]Response{{Image: "http://" + r.Host + "/image"}})
					} else {
						fmt.Fprint(w, tc.body)
					}
				case "/image":
					w.WriteHeader(tc.imageStatus)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			got, err := New(server.URL + "/today").GetQuoteOfTheDay(context.Background())
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("GetQuoteOfTheDay = %v, %v; want %s", got, err, tc.wantErr)
			}
		})
	}
}

func TestGetQuoteOfTheDayCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("canceled request reached server")
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := New(server.URL).GetQuoteOfTheDay(ctx)
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("GetQuoteOfTheDay = %v, %v; want cancellation", got, err)
	}
}
