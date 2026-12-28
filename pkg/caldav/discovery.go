package caldav

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

func (c *Client) DiscoverPrincipal(ctx context.Context) error {
	xmlPayload := `<?xml version="1.0" encoding="utf-8" ?>
	<propfind xmlns="DAV:">
        <prop>
            <current-user-principal/>
        </prop>
    </propfind>`

	ms, err := c.sendAndDecodeRequest(ctx, "PROPFIND", c.baseURL.String(), "0", xmlPayload)
	if err != nil {
		return fmt.Errorf("error executing request: %w", err)
	}

	if !strings.Contains(ms.Response[0].Propstat[0].Status, "200") {
		return fmt.Errorf("discovery principal failed: %s", ms.Response[0].Propstat[0].Status)
	}

	principal, err := url.Parse(ms.Response[0].Propstat[0].Prop[0].CurrentUserPrincipal.HRef)
	if err != nil {
		return err
	}

	c.principalURL = c.baseURL.ResolveReference(principal)
	return nil
}

func (c *Client) DiscoverCalendarHome(ctx context.Context) error {
	xmlPayload := `<?xml version="1.0" encoding="utf-8" ?>
	<propfind xmlns="DAV:"
          xmlns:C="urn:ietf:params:xml:ns:caldav"
          xmlns:A="http://apple.com/ns/ical/">
		<prop>
			<C:calendar-home-set/>
		</prop>
	</propfind>`

	ms, err := c.sendAndDecodeRequest(ctx, "PROPFIND", c.principalURL.String(), "0", xmlPayload)
	if err != nil {
		return fmt.Errorf("error executing request: %w", err)
	}

	if !strings.Contains(ms.Response[0].Propstat[0].Status, "200") {
		return fmt.Errorf("obtaining home set failed: %s", ms.Response[0].Propstat[0].Status)
	}

	if ms.Response[0].Propstat[0].Prop[0].CalendarHomeSet.HRef == "" {
		return fmt.Errorf("calendar home is empty")
	}

	home, err := url.Parse(ms.Response[0].Propstat[0].Prop[0].CalendarHomeSet.HRef)
	if err != nil {
		return err
	}

	c.calendarHomeURL = c.baseURL.ResolveReference(home)
	return nil
}
