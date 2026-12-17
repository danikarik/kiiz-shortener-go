# kiiz-shortener-go

A URL shortener built with [Laravel for Go](https://laravel.com/go/docs) (v0.4, beta) and an Inertia + React + Tailwind frontend. Postgres stores the links. Redis or Valkey caches redirects, counts clicks, rate-limits link creation and backs the queue, cache and sessions. Every setting comes from environment variables, so the same repository runs on any platform.

## Requirements

- [mise](https://mise.jdx.dev), which installs Go, Node and pnpm from `mise.toml`
- Docker, for the local Postgres and Valkey in `docker-compose.yml`
- The [Laravel CLI](https://laravel.com/go/docs/installation) (`laravel`), which the database tasks use

## Getting started

Install the tools and dependencies:

```bash
mise install
mise run packages
```

Create your `.env` and an application key:

```bash
cp .env.example .env
laravel key:generate
```

Point `.env` at the local services. Compose publishes Postgres on port 5433 and Valkey on port 6380:

```ini
DATABASE_URL=postgres://shortener:shortener@127.0.0.1:5433/shortener
REDIS_URL=redis://127.0.0.1:6380

CACHE_STORE=redis
QUEUE_CONNECTION=redis
SESSION_DRIVER=redis
```

Start Postgres and Valkey, then run the migrations:

```bash
mise run db:prepare
```

Start the app:

```bash
mise run dev
```

This runs the server, queue worker, scheduler and Vite together. The app is at http://127.0.0.1:8000. Press Ctrl+C to stop everything. This project uses `mise run dev` instead of `laravel dev`, so `package.json` has no `dev` script.

## Tasks

| Task | What it does |
| --- | --- |
| `mise run packages` | Install Go modules and pnpm dependencies |
| `mise run dev` | Run the server, queue worker, scheduler and Vite, rebuilding on changes |
| `mise run db:prepare` | Start Postgres and Valkey, create the database if missing, then migrate |
| `mise run db:fresh` | Drop every table, run every migration and seed |
| `mise run test` | Run the Go tests (`-v` for verbose, `-- <flags>` for extra `go test` flags) |
| `mise run fmt` | Format Go with gofmt and everything else with Oxfmt |
| `mise run lint` | Vet Go and lint the frontend with Oxlint and tsc |
| `mise run accessories:up` | Start Postgres and Valkey |
| `mise run accessories:down` | Stop Postgres and Valkey, keeping their data |
| `mise run accessories:remove` | Stop Postgres and Valkey and delete their data |

Run `mise tasks` to list them all.

## Configuration

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | The Postgres database that stores the links |
| `REDIS_URL` | The Redis or Valkey server |
| `REDIS_DB` / `REDIS_CACHE_DB` | The Redis databases for app data and for the cache (default 0 and 1) |
| `CACHE_STORE`, `QUEUE_CONNECTION`, `SESSION_DRIVER` | Set to `redis` to keep the cache, queue and sessions in Redis |
| `SERVER_HOST` / `SERVER_PORT` | The address the server listens on (default `127.0.0.1:8000`) |
| `KIIZ_CLOUD` | Set to `true` on [Kiiz](https://kiiz.cloud) so the app trusts Kiiz's load balancer |
| `KIIZ_TRUSTED_PROXIES` | Optional on Kiiz: the proxy networks to trust, comma-separated (default `*`) |

`.env.example` lists every setting the scaffold reads.

### Behind a load balancer

The app needs to trust its load balancer, so that rate limits count each visitor's IP and `short_url` uses the scheme visitors requested.

- **Laravel Cloud:** nothing to set. Laravel trusts Cloud's proxy on its own.
- **Kiiz:** set `KIIZ_CLOUD=true`, and set `APP_URL` to the app's public URL. The [kiiz-laravel-go](https://github.com/seithq/kiiz-laravel-go) package, installed in `bootstrap/app.go`, does the rest. Don't set `LARAVEL_CLOUD=true` there.

Locally, leave both unset.

## License

[MIT](LICENSE.md)
