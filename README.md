# Laravel Wrapped 2026

A "Wrapped" for your organization's year on Laravel Cloud: deploys, peak hours, streaks, favorite apps, commit trivia and your Cloud personality, as shareable story slides. Built with [Laravel for Go](https://laravel.com/go) and Inertia + React.

Independent project, not affiliated with Laravel.

## How it works

1. You paste a Laravel Cloud API token (ideally read-only and expiring in 1 or 7 days).
2. The app only calls `GET` endpoints on `https://cloud.laravel.com/api`: organization, token, applications with their environments, each environment's deployments and, if the token allows it, databases and caches.
3. It computes the 2026 stats in your browser's timezone, caches them for 30 days and redirects you to `/wrapped/{id}` so you can share the link.

The token is only used during that request: it is never stored, never flashed to the session (`DontFlash`) and never sent to the browser.

### Recommended token permissions

- `application.view` and `environment.view` (required)
- `database_cluster.view` and `cache.view` (optional, for the infrastructure slide)

If the token has any permission that doesn't end in `.view`, the Wrapped shows a warning.

### Limits

- The Cloud API can't filter deployments by date, so they're paged newest first and paging stops once it reaches 2025 (at most 25 pages per environment and 60 environments).
- The API allows 120 requests per minute per organization. The client retries 429s honoring `Retry-After`.
- `POST /wrapped` is limited to 5 requests per minute per visitor.

## Local development

Requires Go 1.27+, Node 22.18+ (or 24) and the Laravel CLI 0.5+.

```bash
npm install
laravel migrate
laravel dev
```

It uses SQLite at `storage/database.sqlite`. `/demo` shows a Wrapped with sample data.

Tests (the Cloud API is faked with `httpclienttest`):

```bash
go test ./...
```

## Deploying to Laravel Cloud

1. Push the repo to GitHub, GitLab or Bitbucket and create the application in Cloud. Cloud detects it as Laravel Go from `go.mod`.
2. Attach a Postgres database (Serverless Postgres is enough). Cloud sets `DATABASE_URL`.
3. Deploy command: `./app migrate --force`.
4. Set `CACHE_STORE=database` and `SESSION_DRIVER=database`, so shared links survive hibernation.
5. Keep the build and start commands Cloud fills in (`npm ci && npm run build && go build … -o app .` / `./app`).
