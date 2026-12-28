# HCC backend conventions

Use the same architecture for each integration.

- `cmd/hcc/main.go`: construct providers and services; inject dependencies.
- `internal/server/<feature>.go`: interpret requests and encode HCC responses as JSON.
- `internal/providers/<feature>/model.go`: HCC domain models and API response/snapshot structs.
- `internal/providers/<feature>/provider.go`: provider interface.
- `internal/providers/<feature>/service.go`: coordinate retrieval and manage caching where appropriate.
- `internal/providers/<feature>/<source>/<source>.go`: provider adapter; retain the reusable client and implement the feature's Provider interface.
- `internal/providers/<feature>/<source>/normalize.go`: translate external data into HCC models.
- `pkg/<source>/client.go`: client struct, constructor and shared transport helpers.
- `pkg/<source>/response.go`: external JSON/XML response structs, when there is a wire response to decode.
- `pkg/<source>/<operation>.go`: source-specific data retrieval and operations. Database clients may define row models alongside their queries.

Constructors: `New()` for clients and concrete providers; `NewService(provider)` for services. Keep dependency fields private and use an explicit import alias (e.g. `openmeteoclient`) when the adapter and reusable package share a name.

Pass `context.Context` as the first parameter to I/O methods, from HTTP handler through service and provider to client. Use `%w` to wrap underlying errors. Do not import HCC internal packages from reusable clients.

The request flows handler → service → provider → client → external system. Data flows back in reverse; the provider normalizes it, the service manages it, and the handler serializes it.

Keep integration-specific differences where they serve a purpose: cache durations, credentials, database versus HTTP transport, discovery, and domain-specific query parameters. Preserve existing JSON contracts unless changing them deliberately with the frontend.
