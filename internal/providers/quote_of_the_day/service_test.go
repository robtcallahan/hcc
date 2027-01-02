package quote_of_the_day

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeProvider struct {
	quote *Quote
	err   error
	ctx   context.Context
	calls int
}

func (p *fakeProvider) GetQuoteOfTheDay(ctx context.Context) (*Quote, error) {
	p.calls++
	p.ctx = ctx
	return p.quote, p.err
}

func TestServiceGetQuoteOfTheDay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	want := &Quote{Quoted: "A test quote.", Author: "Test author", Image: []byte{1, 2, 3}}
	p := &fakeProvider{quote: want}
	got, err := NewService(p).GetQuoteOfTheDay(ctx)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetQuoteOfTheDay = %+v, %v; want %+v", got, err, want)
	}
	if p.calls != 1 || p.ctx != ctx {
		t.Error("expected one provider call with original context")
	}
}

func TestServiceGetQuoteOfTheDayError(t *testing.T) {
	want := errors.New("quote unavailable")
	got, err := NewService(&fakeProvider{err: want}).GetQuoteOfTheDay(context.Background())
	if got != nil || !errors.Is(err, want) {
		t.Fatalf("GetQuoteOfTheDay = %v, %v; want provider error", got, err)
	}
}
