package rss

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/news"
	rssclient "github.com/robtcallahan/hcc/pkg/rss"
)

func TestNormalizeResponse(t *testing.T) {
	date := time.Date(2027, time.January, 2, 12, 0, 0, 0, time.UTC)
	channel := &rssclient.Channel{Title: "Example news", Items: []rssclient.Item{
		{GUID: "bad", Title: "Invalid date", PubDate: "yesterday"},
		{GUID: "good", Title: "News", Link: "https://example.test/news",
			Description: "<p>Summary</p>", Author: "Reporter", PubDate: date.Format(time.RFC1123),
			Categories: []rssclient.Category{{Name: "Science"}, {Name: "Technology"}},
			Media: []rssclient.Media{{URL: "https://example.test/small", Width: 140}, {URL: "https://example.test/large", Width: 700}}},
	}}
	got, err := normalizeResponse(channel)
	want := []news.Article{{ID: "good", Title: "News", URL: "https://example.test/news",
		Description: "<p>Summary</p>", Author: "Reporter", Source: "Example news",
		PublishedAt: date, Categories: []string{"Science", "Technology"},
		Images: []news.Image{{URL: "https://example.test/small", Width: 140}, {URL: "https://example.test/large", Width: 700}}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeResponse = %+v, %v; want %+v", got, err, want)
	}
	got, err = normalizeResponse(&rssclient.Channel{})
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("expected non-nil empty articles, got %#v, %v", got, err)
	}
}

func TestProviderGetNews(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"success", http.StatusOK, "<rss><channel><title>Example</title><item><guid>1</guid><title>Article</title><pubDate>Sat, 02 Jan 2027 12:00:00 GMT</pubDate></item></channel></rss>", ""},
		{"upstream error", http.StatusServiceUnavailable, "", "HTTP 503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			u, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			p := &Provider{client: rssclient.New(u)}
			got, err := p.GetNews(context.Background())
			if tc.wantErr != "" {
				if got != nil || err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("GetNews = %v, %v; want %s", got, err, tc.wantErr)
				}
				return
			}
			if err != nil || len(got) != 1 || got[0].ID != "1" || got[0].Source != "Example" {
				t.Fatalf("GetNews = %+v, %v", got, err)
			}
		})
	}
}
