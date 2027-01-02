# AGENTS.md

This file provides guidance to AI coding agents when working with code in this repository.

## Overview

Flaguinho is a feature-flag / feature-toggle service written in Go (stdlib `net/http`). It exposes two independent domains with different CAP trade-offs:

- **Feature Flag (AP)** - SDK caches flags in memory and refreshes them via periodic HTTP polling; the app always gets an answer even during network failures (eventual consistency).
- **Content Hub (CP)** - dynamic content served by the API with strong consistency (always the freshest value). The Go SDK polls into a cache, so its reads are eventually consistent.

The repo ships both the **server** (`cmd/`, `internal/`) and the **client SDKs** (`sdk/`) that applications import via `go get github.com/caramelotech/flaguinho/sdk`. The SDK is its own Go module (`sdk/go.mod`, no external dependencies, Go 1.26+); the root module uses it through a `replace`. SDK versions are tagged `sdk/vX.Y.Z`.

## Commands

```sh
go run ./cmd/flaguinho       # run the server (listens on :3000, or PORT)
make seed                    # rewrite legacy admin/member accounts to owner and grants
make sdk-key                 # ask for the project username and print an SDK password for PROJECT_SDK_SECRETS
go test ./... --race         # server tests (matches CI)
go -C sdk test ./... --race  # SDK tests: ./... at the root does not include them
go test ./internal/featureflag -run TestName   # single package / single test
docker-compose up -d         # full stack: app + MongoDB + mongo-express (:8081)
make web                     # build the dashboard into internal/dashboard/dist (needs Node, see web/.nvmrc)
make web-dev                 # dashboard dev server with hot reload, proxies /v1 to :3000
make web-test                # dashboard tests (Vitest)
make ci                      # run the same validations as CI locally (fmt, web, web-test, test, build, govulncheck)
```

CI (`.github/workflows/ci.yml`, Go version from `go.mod`) runs on pull requests and pushes to `main`/`master`/`develop`: `gofmt` check, dashboard build and tests, server and SDK tests with `--race`, SDK tests again on the minimum Go version of `sdk/go.mod`, `go build`, and `govulncheck` on both modules. The `image` job builds the Docker image, starts it and runs the `009-07` test against it (`DASHBOARD_TEST_URL`, skipped when unset). On push to `main` it additionally builds/pushes the Docker image, tagged `caramelotech/flaguinho:{short commit sha}` and `latest`.

`loadtest` is a manual load test against a running server (`go run ./loadtest`): it reads flags through the SDK while toggling one of them, and exits with 1 on read errors or stale values.

MongoDB tests run only when `MONGODB_TEST_URI` is set (CI sets it); with `make infra-up`: `MONGODB_TEST_URI=mongodb://admin:password@localhost:27017 go test ./...`.

## Runtime prerequisites & gotchas

- **Required env vars** (validated by `cleanenv` in `internal/env/env.go`, `env-required`): `SECRET_KEY`, `PROJECT_SDK_SECRETS`. The SDK secret is a JSON object of `project` to secret; `{}` is valid. Invalid JSON stops startup. `SERVICE_CLIENT_AT` and `SDK_CLIENT_AT` are no longer read. On startup, after `SeedFirstAdmins`, the server rewrites legacy `admin`/`member` accounts to `owner` and `grants` before serving. `make seed` repeats that rewrite.
- **`REPOSITORY_TYPE`** selects the persistence backend: `jsonfile` (default in code) writes to `data/*.json` under the CWD (git-ignored; files left in the CWD by older versions are moved there at startup); `mongodb` (used by docker-compose) requires `MONGODB_URI` and `MONGODB_NAME`. Any other value stops the startup.
- **Auth is per route.** `internal/app.NewRouter` applies only `middlewares.Logger` and a body-size limit to everything. Each handler protects its own routes in its route table, so a new route is public until you wrap it. `/dashboard/` is public on purpose: it only serves the static app, and every API route behind it checks the session.
- **The dashboard is not in git.** `internal/dashboard/dist` only versions a `.gitkeep`, so `go build` and `go test` work without Node. Without `make web`, `/dashboard/` answers `503` and the API works normally. The Docker image builds it.

## Architecture

Request flow: `cmd/flaguinho/main.go` → `internal/app.NewRouter` registers the route map of each domain on a single `http.ServeMux` using Go 1.22 method+path patterns (e.g. `PATCH /featureflag/{project}`, `GET /featureflag/{project}/sdk/{key}`).

Every route is also served under `/v1`. `internal/health` owns `/ping`, `/ready` and `/metrics` (`expvar`, fed by `middlewares.Logger`).

`internal/auth` (login), `internal/user` (accounts, roles and per-project permissions), `internal/dashboard` (embeds and serves the admin panel built from `web/`) and `internal/audit` (change log, used by the services and without routes) support the two domains.

Each domain (`internal/featureflag`, `internal/contenthub`) follows the same layering:

- `*_handle.go` - HTTP handlers; owns its route table and URL prefix. Feature-flag admin routes use `middlewares.RequireLogin`, and flag writes also check the login role (`viewer`, `writer`, `admin`, or owner). SDK flag reads, metrics status and metrics ingest use the project secret from `PROJECT_SDK_SECRETS`. Content Hub list and `GET /contenthub/sdk/{key}` accept any `PROJECT_SDK_SECRETS` value or a login. Content Hub writes and `GET /contenthub/{key}` require login; writes also require owner. User routes require login and apply the owner/admin grant table.

**Updates via polling:**
- There is no server-push channel - flag changes are picked up by the SDK on its next poll. The service layer just persists to the repository on create/update; there is no pub/sub or SSE.
- The SDK (`sdk/featureflag/sdk.go`) on startup fetches all flags over HTTP into an in-memory map, then `Listen` runs a ticker (`sdk/internal/poll`, interval set by `WithEventualConsistency`) that re-fetches all flags and replaces the whole map, so flags deleted on the server also leave the cache; on error it keeps the last map. `Listen` blocks until its context is cancelled, so it's typically run in a goroutine.

**Strategy evaluation** (percentage / session-based rollout, only for active flags: `active: false` turns the flag off for everyone) is shared logic used both server-side (`Entity.SetStrategy`) and in the SDK (`Flag.ValidateStrategy` / `Balancer` / `Increment`). The strategy types and evaluation live only in `sdk/stg` (including Content Hub's `BalancerStrategy` / `SessionsStrategies`); `internal/strategy` aliases them and adds the DTO. The server may import `sdk/stg`; the SDK must never import `internal/`.

**Auth model** (`internal/middlewares`): machine auth compares the raw `Authorization` header with `PROJECT_SDK_SECRETS` for the path project. That secret reads that project's flags, reads metrics status and writes metrics. It does not write flags. Any SDK secret reads the Content Hub list and `/contenthub/sdk/{key}`. Login sessions are a JWT cookie (`internal/authutils`) issued by `/auth` and checked by `RequireLogin`, `RequireReaderOrLogin`, `RequireSDKOrLogin` and `RequireContentHubReader`. Accounts use `owner` plus per-project `grants` (`viewer`, `writer`, `admin`). `middlewares.Authentication` is not used by any route.

**Dashboard (`web/`):** React, React Router and Vite in TypeScript, served at `/dashboard/`. It only uses the public JSON API: `src/api.ts` is the single place that calls `fetch` and knows the `/v1` prefix, and `src/session.tsx` handles the end of the session and the forced password change. Colors, logo and favicon are imported from `site/assets`, so do not declare colors in `web/`. `/auth/login` only redirects to `/dashboard/login`.

**Cross-cutting packages (`internal/`):** `ctxlog` (slog logger carried in context, injected by `middlewares.Logger`), `ctxutils` (typed context get/set), `errorutils` (typed errors and the HTTP helpers; see "HTTP handler conventions"), `jsonfile` (atomic writes; repositories hold the lock), `mongodb` (`Connect` and index helpers; `mongodbtest.NewDatabase` gives tests a throwaway database).

## HTTP handler conventions

Handlers read and answer requests through the helpers in `internal/errorutils/http.go`:

| Case | Use |
| --- | --- |
| Read a JSON body | `errorutils.DecodeJSON(r, &payload)` |
| Answer with a JSON body | `errorutils.WriteJSON(w, status, body)` |
| Answer without a body (201, 204) | `w.WriteHeader(status)` |
| Answer with an error | `errorutils.WriteHTTP(w, r, err)`, then `return` |

```go
b, err := json.Marshal(DtoFromDomain(ff))
if err != nil {
	errorutils.WriteHTTP(w, r, err)
	return
}

errorutils.WriteJSON(w, http.StatusOK, b)
```

- `WriteJSON` is the only place that sets `Content-Type: application/json`. Do not set it in a handler, and do not send JSON with `w.Write` or `json.NewEncoder(w)`: the response goes out as `text/plain`.
- Marshal before writing, so a failure can still become a 500.
- Do not add a middleware that sets the `Content-Type` for every route: the dashboard, redirects and errors are not JSON.
- Choose the error status with a typed error: `NewValidationError` (400), `NewNotFoundError` (404) or `NewConflictError` (409). `WriteHTTP` answers 413 for an oversized body and turns any other error into a 500, with the detail only in the log.
- Error bodies are plain text. Some older handlers write them with `w.WriteHeader` + `w.Write`; do not copy that in new code.

## HTTP reference

- Manual request collection (Bruno): `.bruno/` (setup in `.bruno/README.md`). Update the matching request when an endpoint changes.
- Runnable examples: `examples/featureflag/main.go`, `examples/contenthub/main.go` (steps in `examples/README.md`).
- User guide: static HTML in `site/`, the only folder published to GitHub Pages (`.github/workflows/pages.yml`). Update the matching page when behavior changes.
- `docs/specs/` holds design specs; they are not published. Specs `001`–`003` are a record of decisions at the time they were written. New implementation specs are a pair: `docs/specs/NNN-slug.md` (contracts and implementation details) and `docs/specs/NNN-slug.feature` (BDD). The shared agent workflow lives in `.agents/`: write specs with `/spec`, implement with `/implement-spec`, and generate the tests from the `.feature` with `/spec-tests` (Go for the server and the SDK, Vitest for the dashboard). Usage: `usage-ai.md`.
