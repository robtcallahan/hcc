package news

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeProvider struct {
	articles []Article
	err      error
	ctx      context.Context
	calls    int
}

func (p *fakeProvider) GetNews(ctx context.Context) ([]Article, error) {
	p.calls++
	p.ctx = ctx
	return p.articles, p.err
}

func TestServiceGetNews(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	want := []Article{{ID: "a", Title: "Test article"}, {ID: "b", Title: "Another article"}}
	p := &fakeProvider{articles: want}
	got, err := NewService(p).GetNews(ctx)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetNews = %+v, %v; want %+v", got, err, want)
	}
	if p.calls != 1 || p.ctx != ctx {
		t.Error("expected one provider call with original context")
	}
}

func TestServiceGetNewsError(t *testing.T) {
	want := errors.New("feed unavailable")
	p := &fakeProvider{err: want}
	got, err := NewService(p).GetNews(context.Background())
	if got != nil || !errors.Is(err, want) {
		t.Fatalf("GetNews = %v, %v; want provider error", got, err)
	}
}
