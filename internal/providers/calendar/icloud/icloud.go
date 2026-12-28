package icloud

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/pkg/caldav"
)

const BaseURL = "https://caldav.icloud.com/.well-known/caldav/"

var _ calendar.Provider = (*Provider)(nil)

type Provider struct {
	client *caldav.Client
}

func New(username, password string) (*Provider, error) {
	client, err := caldav.New(BaseURL, username, password)
	if err != nil {
		return nil, fmt.Errorf("failed to create caldav client: %w", err)
	}
	return &Provider{
		client: client,
	}, nil
}

func (p *Provider) GetCalendars(ctx context.Context) ([]calendar.Calendar, error) {
	err := p.client.DiscoverPrincipal(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendars: %w", err)
	}

	err = p.client.DiscoverCalendarHome(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendars: %w", err)
	}

	caldavCalendars, err := p.client.DiscoverCalendars(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendars: %w", err)
	}

	return normalizeCalendars(caldavCalendars), nil
}

func (p *Provider) GetEvents(ctx context.Context, calendarID string, startDate, endDate time.Time) ([]calendar.Event, error) {
	calURL, err := url.Parse(calendarID)
	if err != nil {
		return nil, err
	}

	caldavEvents, err := p.client.GetEvents(ctx, calURL, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	return normalizeEvents(caldavEvents), nil
}
