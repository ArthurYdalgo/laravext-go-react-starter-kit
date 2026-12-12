# Laravext Go React Starter Kit

The [Laravext React starter kit](https://github.com/arthurydalgo/laravext-react-starter-kit) on [Laravel for Go](https://github.com/laravel/go). The frontend is the same React app, file for file, and the Go backend serves the same pages and JSON endpoints, so the two kits look and behave the same.

It includes:

- Login with "remember me" and throttling, registration, logout
- Password reset by email
- Email verification
- Password confirmation
- A dashboard with a collapsible sidebar
- Profile, password and appearance (light/dark) settings, and account deletion

## Requirements

- Go 1.27
- Node 22.18 or later
- MySQL
- A checkout of [laravext-go](https://github.com/arthurydalgo/laravext-go) next to this repository. It isn't published yet, so `go.mod` points at `../laravext-go`.

## Setup

```sh
cp .env.example .env        # DATABASE_URL=mysql://root@127.0.0.1:3306/laravext_go
go run . key:generate
go run . migrate --seed     # creates test@example.com with the password "password"
npm install
npm run dev                 # the Go server, a queue worker, and Vite
```

Open http://localhost:8000.

Emails (password resets, verification links) are queued and go to the log with `MAIL_MAILER=log`, so `npm run dev` runs a queue worker.

## How it maps to the PHP kit

| PHP kit | Here |
| --- | --- |
| `routes/laravext.php`, `routes/web.php` | `routes/web.go` registers the nexus pages with `resources.Laravext.Routes`, plus the pages that need their own route name or handler |
| `routes/api.php` (with session) | The same `/api/...` endpoints, on the web group of `routes/web.go` so they share the session |
| `app/Http/Controllers` | `handlers/` |
| `HandleLaravextRequests::share` | `share` in `bootstrap/app.go` |
| `@routes` (Ziggy) | `routes/ziggy.go` shares the routes as the `ziggy` prop, and `resources/js/app.tsx` gives it to `route()` from `ziggy-js` |
| `app.blade.php` | `resources/views/app.html` |
| Pest tests | `tests/feature`, run with `go test ./...` |

## Commands

```sh
go test ./...          # feature tests (need MySQL; they create their own test database)
go run . route:list
npm run build          # production assets
npm run build:ssr      # plus the SSR bundle; set LARAVEXT_JAVASCRIPT_SERVER_SIDE_RENDERING_ENABLED=true and run npm run ssr
npm run types:check
```
