package todo

import (
	"context"
	"time"
)

type Provider interface {
	GetToday(ctx context.Context, date time.Time) ([]Project, error)
}
