# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Money and Documents

- Money is `numeric.Decimal`, never `float64`. Totals are computed on the server only (`actions.DocumentTotals`); nothing the client sends for an amount is read.
- Lock order, project-wide: `documents` rows in ascending id, then the `document_sequences` row. Every state change re-reads its row under `LockForUpdate` inside the transaction and checks status there.
- Inside `db.Transaction`, pass the callback's `ctx` to every model and db call, never the request.
- Every query goes through the owner (`model.Related[...](models.CurrentUser(r), "...")`), so another user's row is a 404.
- A document's seller, buyer and VAT flags are snapshots taken at creation. Render a document from its own row, never from the live business or customer.
- "Today" for document dates and number periods is `actions.Today(ctx)` (Thailand), not `date.Today`.
- Foreign keys that must refuse a delete use `NoActionOnDelete()`: PostgreSQL reports `RESTRICT` as SQLSTATE 23001, which `db.FailureOf` does not classify as a foreign key violation.

## Ledger and Attachments

- Summary and dashboard figures are before VAT (`documents.subtotal`, `ledger_entries.amount`). Receipts are income by query (`type = 'receipt' and status <> 'void'`); they are never copied into `ledger_entries`.
- An attachment's path comes only from the owner's row; nothing the client sends reaches a path. A file is stored after validation passes and deleted only after the row write succeeds.
- A route that receives an upload sets its own `.Timeout(...)`: the 30 s deadline includes receiving the body.
- A response that serves a private file sets `Cache-Control: private, no-store`.

## Printed Documents and Screens

- On screen, every cell or span holding user text uses `wrap-anywhere`, not `break-words`: one long token otherwise pushes the money column out of its scroll box. Check each list with a 40-character token in a description.

- In `resources/views/documents/pdf.html`, a Thai heading that can be the first line of a page needs `line-height: 1.6` or more (stacked tone marks are clipped at the page top otherwise), and every element holding user text needs `overflow-wrap: anywhere`. Check a PDF change by rasterising page 1 and reading the title's last syllable.
- Every screen is checked at 390 px before it is called done: action rows wrap, and no table may cut a money figure at the edge of its scroll container.
- Every route answers 503 after 30 s; a timeout inside a handler must be shorter than that or it never fires.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
