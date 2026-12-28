# Home Command Center (HCC)

A configurable, self-hosted dashboard that brings everyday information together on a dedicated display. HCC is designed for a large monitor in the home, with an emphasis on readability, modularity, and simple operation.

HCC is also a personal software engineering project for exploring Go, JavaScript, APIs, data integration, SVG, and clean application architecture.

## Features

| Widget | Data source | Status |
| --- | --- | --- |
| Analog and digital clocks | Local time | Implemented |
| Current weather | Open-Meteo | Implemented |
| Seven-day forecast | Open-Meteo | Implemented |
| Monthly calendar | iCloud via CalDAV | Implemented |
| Today's events | iCloud via CalDAV | Implemented |
| Things To Do | Things 3 local SQLite database | Implemented |
| Quote of the Day | ZenQuotes | Implemented |
| News | The Guardian RSS feed | Backend implemented; widget in progress |
| Stock Market | To be determined | Planned |

## Technology

- **Backend:** Go, standard-library HTTP server, JSON and XML decoding.
- **Frontend:** Vanilla JavaScript (ES modules), HTML, CSS Grid, Flexbox, and SVG.
- **Data integration:** HTTP APIs, CalDAV/iCalendar, RSS, and read-only SQLite.
- **Configuration:** JSON-driven layout and widget settings.

No frontend build tool or JavaScript framework is required.

## Getting started

### Prerequisites

- Go 1.27.3 or a compatible newer version (see [go.mod](go.mod)).
- A modern web browser.
- Internet access for weather, calendar, quotes, and news.
- An iCloud account and app-specific password for calendar access.
- Optional: Things 3 for macOS, with its local database available to the server.

### Run locally

Clone the repository and run all commands from its root so the server can find `web/` and `config/dashboard.json`.

```bash
git clone https://github.com/robtcallahan/hcc.git
cd hcc
go mod download
```

Set calendar credentials in your shell environment (use an app-specific password, not your regular Apple Account password):

```bash
export CALDAV_USERNAME="your-apple-account-email"
export CALDAV_PASSWORD="your-app-specific-password"
```

Start the server:

```bash
go run ./cmd/hcc -addr 127.0.0.1:8081
```

Open [http://localhost:8081](http://localhost:8081) in your browser. Full-screen mode is recommended for the dedicated display.

The default listen address is `:8081`. HCC currently has no built-in authentication; restrict access to trusted devices and networks, and do not expose its personal calendar and task data directly to the public internet. Never commit credentials.

### Things integration

HCC discovers the Things 3 database in the current macOS user's Library directory. If automatic discovery fails or finds multiple databases, supply the path explicitly:

```bash
go run ./cmd/hcc -addr 127.0.0.1:8081 -things-db "/path/to/main.sqlite"
```

The database is opened read-only. The integration retrieves scheduled, incomplete tasks for Today and groups them by project. Things is optional: the other widgets can operate if its database is unavailable.

## Dashboard configuration

Edit [config/dashboard.json](config/dashboard.json) to customize the dashboard. The current layout uses 24 columns and 8 rows.

- `layout.columns`, `layout.rows`, and `layout.gap` define the grid.
- `sources.weather` defines location and refresh settings.
- Each widget has a unique `id`, a `type`, and an `enabled` flag.
- `column` and `row` specify its starting position (one-based).
- `width` and `height` specify how many grid cells it spans.

For example, an analog clock occupying five columns and two rows:

```json
{
  "id": "clock-analog",
  "type": "clock-analog",
  "style": "analog",
  "enabled": true,
  "column": 1,
  "row": 1,
  "width": 5,
  "height": 2
}
```

The news configuration includes planned frontend filtering settings: `lookbackHours`, `maxItems`, `includeCategories`, and `excludeCategories`. These are not yet applied by the news widget.

## Architecture

HCC separates reusable data clients from application-specific providers, services, and presentation logic.

```text
Browser / widget
    ↓ HTTP
Handler          internal/server/
    ↓
Service          internal/providers/<feature>/
    ↓
Provider         internal/providers/<feature>/<source>/
    ↓
Client           pkg/<source>/
    ↓
External API or database
```

Data returns through the same layers in reverse. Providers normalize external response formats into HCC domain models; services coordinate data retrieval and implement caching where appropriate; handlers serialize the results as JSON.

```text
cmd/
  hcc/                  Server entry point and dependency wiring
  caldav-check/         Calendar integration diagnostic
  things-check/         Things integration diagnostic
  news-check/           News integration diagnostic
config/
  dashboard.json        Grid and widget configuration
internal/
  providers/            Domain models, interfaces, services, adapters
  server/               HTTP routing and handlers
pkg/
  caldav/               CalDAV client and iCalendar parsing
  openmeteo/            Weather API client
  rss/                  RSS client and XML response models
  things/               Things SQLite client
  zenquotes/            Quote API client
web/
  css/                  Dashboard and widget styles
  js/core/              Layout, registry, and widget lifecycle
  js/widgets/           Individual widget modules
docs/
  backend-conventions.md
```

See [Backend conventions](docs/backend-conventions.md) for file responsibilities, constructor conventions, and guidance for creating additional providers.

## HTTP API

All endpoints return JSON on success.

| Endpoint | Description |
| --- | --- |
| `GET /api/dashboard` | Dashboard configuration |
| `GET /api/weather?lat=39.18&lon=-78.16` | Current weather and forecast |
| `GET /api/calendar` | Current month's calendars and events |
| `GET /api/todos` | Today's Things tasks, grouped by project |
| `GET /api/qotd` | Quote of the day |
| `GET /api/news` | Normalized RSS articles |

Example:

```bash
curl -fsS http://localhost:8081/api/news | jq .
```

## Development and testing

Run the Go test suite:

```bash
go test ./...
```

The integration check commands allow providers or clients to be exercised without starting the dashboard server:

```bash
go run ./cmd/caldav-check
go run ./cmd/things-check
go run ./cmd/news-check
```

These checks use real data sources and require the appropriate credentials or local database.

To add a widget, create its module under `web/js/widgets/`, register it in `web/js/core/registry.js`, configure it in `config/dashboard.json`, and implement its `mount(element, config)` and cleanup lifecycle. For external data, follow the backend conventions above.

## Roadmap

- Complete the news widget, including category filtering and a rolling publication-time window.
- Stock market data and presentation.
- Slideshow and additional dashboard layouts.
- Hydroponics and environmental sensor monitoring.
- Additional personal information widgets.

## Data sources

- [Open-Meteo](https://open-meteo.com/)
- [Apple iCloud](https://www.icloud.com/)
- [Things by Cultured Code](https://culturedcode.com/things/)
- [ZenQuotes](https://zenquotes.io/)
- [The Guardian](https://www.theguardian.com/us-news/rss)

Third-party data and images remain subject to their respective providers' terms and attribution requirements.
