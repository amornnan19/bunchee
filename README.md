# bunchee

Online accounting for small Thai businesses: quotations, invoices, receipts and tax invoices.
Built on [Laravel for Go](https://laravel.com/go) with Inertia, React and PostgreSQL.

## Requirements

- Go 1.27+
- Node.js LTS
- Docker (for the local PostgreSQL)
- The [Laravel CLI](https://laravel.com/go/docs/installation)

## Running locally

```sh
cp .env.example .env
go run . key:generate
npm ci
docker compose up -d
laravel migrate
laravel dev
```

The app is served at http://127.0.0.1:8000. PostgreSQL listens on `127.0.0.1:54330` with development-only credentials.

## Checks

```sh
go vet ./...
go test ./...
npm run types:check
npm run check
```

Tests need the PostgreSQL container running; the test runner creates its own `bunchee_test_N` databases.

## License

MIT
