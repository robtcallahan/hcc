package rss

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestGetChannel(t *testing.T) {
	const body = `<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:media="http://search.yahoo.com/mrss/">
	<channel><title>Example</title><link>https://example.test</link><description>Feed</description>
	<item><title>Article</title><link>https://example.test/a</link><description>&lt;p&gt;Summary&lt;/p&gt;</description>
	<category domain="https://example.test/science">Science</category><category>Technology</category>
	<pubDate>Sat, 02 Jan 2027 12:00:00 GMT</pubDate><guid>id-a</guid>
	<dc:creator>Reporter</dc:creator><media:content width="700" url="https://example.test/img"/>
	</item></channel></rss>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/feed" || r.URL.Query().Get("section") != "science" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, body)
	}))
	defer server.Close()
	u, err := url.Parse(server.URL + "/feed?section=science")
	if err != nil {
		t.Fatal(err)
	}
	got, err := New(u).GetChannel(context.Background())
	want := &Channel{Title: "Example", Link: "https://example.test", Description: "Feed", Items: []Item{{
		Title: "Article", Link: "https://example.test/a", Description: "<p>Summary</p>",
		Author: "Reporter", GUID: "id-a", PubDate: "Sat, 02 Jan 2027 12:00:00 GMT",
		Categories: []Category{{Name: "Science", Domain: "https://example.test/science"}, {Name: "Technology"}},
		Media: []Media{{Width: 700, URL: "https://example.test/img"}},
	}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetChannel = %+v, %v; want %+v", got, err, want)
	}
}

func TestGetChannelErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"HTTP error", http.StatusBadGateway, "", "HTTP 502"},
		{"invalid XML", http.StatusOK, "<rss><channel>", "decode rss response"},
		{"wrong root", http.StatusOK, "<html></html>", "decode rss response"},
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
			got, err := New(u).GetChannel(context.Background())
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("GetChannel = %v, %v; want %s", got, err, tc.wantErr)
			}
		})
	}
}

func TestGetChannelCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("canceled request reached server")
	}))
	defer server.Close()
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := New(u).GetChannel(ctx)
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("GetChannel = %v, %v; want cancellation", got, err)
	}
}
