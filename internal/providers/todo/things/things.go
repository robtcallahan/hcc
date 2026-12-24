package things

import (
	"context"
	"fmt"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/todo"
	thingsclient "github.com/robtcallahan/hcc/pkg/things"
)

var _ todo.Provider = (*Provider)(nil)

type Provider struct {
	client *thingsclient.Client
}

func New(dbPath string) (*Provider, error) {
	client, err := thingsclient.New(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create Things client: %w", err)
	}

	return &Provider{client: client}, nil
}

func (p *Provider) GetToday(ctx context.Context, date time.Time) ([]todo.Project, error) {
	tasks, err := p.client.GetToday(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve Things tasks: %w", err)
	}

	return normalizeTasks(tasks), nil
}

func (p *Provider) Close() error {
	return p.client.Close()
}
