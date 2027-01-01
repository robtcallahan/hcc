package twelvedata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
)

func TestGetQuote(t *testing.T) {
	data, err := os.ReadFile("testdata/quote-response.json")
	if err != nil {
		t.Fatal(err)
	}

	httpServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/quote" {
				t.Errorf("Unexpected path: %s", r.URL.Path)
			}
			q := r.URL.Query()
			if q.Get("symbol") != "CRWD" {
				t.Errorf("Unexpected symbol: %s", q.Get("symbol"))
			}
			if q.Get("apikey") != "secret_api_key_so_very_secret" {
				t.Errorf("Unexpected apikey: %s", q.Get("apikey"))
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		},
	))
	defer httpServer.Close()

	u, _ := url.Parse(httpServer.URL)
	client := New(u, "secret_api_key_so_very_secret")

	resp, err := client.GetQuote(context.Background(), "CRWD")
	if err != nil {
		t.Fatalf("GetQuote returned error: %v", err)
	}

	if resp.Close != 263.13000 {
		t.Errorf("Close = %v; want 263.13000",
			resp.Close)
	}
}

func TestGetQuoteHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	u, _ := url.Parse(server.URL)
	client := New(u, "secret_api_key_so_very_secret")

	if _, err := client.GetQuote(context.Background(), "CRWD"); err == nil {
		t.Fatal("expected an error for an unsuccessful HTTP response")
	}
}

func TestGetQuoteDecodeError(t *testing.T) {
	data, err := os.ReadFile("testdata/quote-response-bad.json")
	if err != nil {
		t.Fatal(err)
	}

	httpServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		},
	))
	defer httpServer.Close()

	u, _ := url.Parse(httpServer.URL)
	client := New(u, "secret_api_key_so_very_secret")

	_, err = client.GetQuote(context.Background(), "CRWD")
	if err == nil {
		t.Fatalf("GetQuote returned error: %v", err)
	}
}
