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
go test ./... --race         # server tests (matches CI)
go -C sdk test ./... --race  # SDK tests: ./... at the root does not include them
go test ./internal/featureflag -run TestName   # single package / single test
docker-compose up -d         # full stack: app + MongoDB + mongo-express (:8081)
make ci                      # run the same validations as CI locally (fmt, test, build, govulncheck, image-scan)
make image-scan              # build the Docker image and scan bases + final image with Trivy
```

CI (`.github/workflows/ci.yml`, Go version from `go.mod`) runs on pull requests and pushes to `main`/`master`/`develop`: `gofmt` check, server and SDK tests with `--race`, SDK tests again on the minimum Go version of `sdk/go.mod`, `go build`, and `govulncheck` on both modules. It then builds the Docker image and scans `golang:1.27.5-alpine`, `alpine:3.25` and the final image with Trivy, failing on CRITICAL/HIGH findings that have a fix. A weekly schedule rebuilds and rescans. On push to `main` it scans again and, if the scan passes, pushes the Docker image tagged `caramelotech/flaguinho:{short commit sha}` and `latest`.

`loadtest` is a manual load test against a running server (`go run ./loadtest`): it reads flags through the SDK while toggling one of them, and exits with 1 on read errors or stale values.

MongoDB tests run only when `MONGODB_TEST_URI` is set (CI sets it); with `make infra-up`: `MONGODB_TEST_URI=mongodb://admin:password@localhost:27017 go test ./...`.

## Runtime prerequisites & gotchas

- **Required env vars** (validated by `cleanenv` in `internal/env/env.go`, `env-required`): `SECRET_KEY`, `SERVICE_CLIENT_AT`, `SDK_CLIENT_AT`. The server `log.Fatal`s at startup if any is missing.
- **`REPOSITORY_TYPE`** selects the persistence backend: `jsonfile` (default in code) writes to `data/*.json` under the CWD (git-ignored; files left in the CWD by older versions are moved there at startup); `mongodb` (used by docker-compose) requires `MONGODB_URI` and `MONGODB_NAME`. Any other value stops the startup.
- **`METRICS_STORE`** enables flag-read metrics independently of `REPOSITORY_TYPE`: `off` (default) or empty disables them; `mongodb` stores events in collection `flag_read_metrics` on `MONGODB_URI`, using `METRICS_MONGODB_NAME` or `MONGODB_NAME`. Missing URI or database name, or any other `METRICS_STORE` value, stops the startup. With metrics on, `/ready` also pings that MongoDB and returns 503 if it does not respond, including when flags use jsonfile.
- **Auth is per route.** `internal/app.NewRouter` applies only `middlewares.Logger` and a body-size limit to everything. Each handler protects its own routes in its route table, so a new route is public until you wrap it.

## Architecture

Request flow: `cmd/flaguinho/main.go` → `internal/app.NewRouter` registers the route map of each domain on a single `http.ServeMux` using Go 1.22 method+path patterns (e.g. `PATCH /featureflag/{project}`, `GET /featureflag/{project}/sdk/{key}`).

Every route is also served under `/v1`. `internal/health` owns `/ping`, `/ready` and `/metrics` (`expvar`, fed by `middlewares.Logger`).

`internal/auth` (login), `internal/user` (accounts, roles and per-project permissions), `internal/dashboard` (admin panel, static files) and `internal/audit` (change log, used by the services and without routes) support the two domains.

Each domain (`internal/featureflag`, `internal/contenthub`) follows the same layering. Flag-read metrics live in `internal/flagmetrics` (separate from flags and from `internal/health`), registered from `internal/app/router.go` so they stay more specific than `GET /featureflag/{project}/{key}`:

- `*_handle.go` - HTTP handlers; owns its route table and URL prefix. Admin routes in both domains are wrapped with `middlewares.RequireServiceOrLogin`, except the routes the SDKs read (`GET /featureflag/{project}/all`, `GET /contenthubs`, `GET /contenthub/sdk/{key}`), which use `middlewares.RequireReaderOrLogin` to also accept `SDK_CLIENT_AT`; Content Hub has no project, so its writes also need the admin role (`middlewares.RequireAdmin`); only the flag SDK route (`/featureflag/{project}/sdk/{key}`) uses `middlewares.Authorization` + `middlewares.CheckPermission(...)`.
- `GET /featureflag/{project}/metrics/status` and `POST /featureflag/{project}/metrics` use `RequireReaderOrLogin`, then `RequirePasswordChanged`, then the same project-access check as the flag routes. `SDK_CLIENT_AT` and `SERVICE_CLIENT_AT` pass without project scope; a member login only reaches a released project. A nil `flagmetrics.Store` means metrics are off: both routes answer `404` and the plain text `metrics_disabled`.
- Flag usage histogram: `GET /featureflag/{project}/metrics/{flag}` uses `RequireServiceOrLogin` plus project access. `SDK_CLIENT_AT` is rejected with 401. Query `from`/`to` (RFC 3339, default last 24h, max 48h) and `step` (`5m` or `1h`, default `1h`). Empty buckets are returned as zero. A missing flag is `404 not found featureflag`. With the metrics store unset the route answers `404 metrics_disabled`.

**Updates via polling:**
- There is no server-push channel - flag changes are picked up by the SDK on its next poll. The service layer just persists to the repository on create/update; there is no pub/sub or SSE.
- The SDK (`sdk/featureflag/sdk.go`) on startup fetches all flags over HTTP into an in-memory map, then `Listen` runs a ticker (`sdk/internal/poll`, interval set by `WithEventualConsistency`) that re-fetches all flags and replaces the whole map, so flags deleted on the server also leave the cache; on error it keeps the last map. `Listen` blocks until its context is cancelled, so it's typically run in a goroutine.
- After the first flag load, `Listen` checks `GET /featureflag/{project}/metrics/status` with the token from `WithToken`. Collection starts only after `200` and `{ "enabled": true }`. `404` with body `metrics_disabled` leaves collection off. `401` or `403` leaves collection off and logs. Network errors, 408, 429, 5xx and any other unconfirmed status retry; unconfirmed status does not turn collection off. Flag polling continues while that check retries.
- A successful `GetFeatureFlag` records `eventId`, `flagName`, `type=read`, `eventAt` and `value` in memory only after collection is on and the buffer is below `FLAGUINHO_METRICS_BUFFER_LIMIT` (default `10000`). Missing flags, defaults, errors and reads before confirmation are not recorded. `sessionID` stays on strategy evaluation and is not stored in the metric. A full buffer drops the new metric, counts the loss and keeps up to 5 samples; `GetFeatureFlag` does not log.
- The metrics Task starts only after collection is confirmed. Every `FLAGUINHO_METRICS_INTERVAL` (default `60s`) it POSTs `/featureflag/{project}/metrics` in batches of at most 2000 events and under 1 MiB. Temporary failures (network, 408, 429, 5xx) return the batch; if new reads already filled the buffer, the failed metric is dropped and the new one stays. `413` discards that batch and continues with a smaller one. `metrics_disabled`, `401` or `403` on POST stop collection, empty the buffer and log. Other permanent responses discard the rejected batch. At the end of the interval, and on `Close`, at most one `ERROR` reports the loss count and up to 5 samples.
- `Close(ctx)` stops the Task and flushes the remaining buffer with `Close`'s context, using the same 2000 / 1 MiB cut. Canceling the `Listen` context does not flush. `Close` without active collection returns `nil` and does not call the API. An expired `Close` deadline returns the context error and writes the aggregated loss log. An application that skips `Close` loses the unsent buffer. Env values that are invalid or `<= 0` fall back to the defaults. The SDK still must not import `internal/`, and `sdk/go.mod` stays without external dependencies. UUID `eventId` values come from `crypto/rand`.

**Strategy evaluation** (percentage / session-based rollout, only for active flags: `active: false` turns the flag off for everyone) is shared logic used both server-side (`Entity.SetStrategy`) and in the SDK (`Flag.ValidateStrategy` / `Balancer` / `Increment`). The strategy types and evaluation live only in `sdk/stg` (including Content Hub's `BalancerStrategy` / `SessionsStrategies`); `internal/strategy` aliases them and adds the DTO. The server may import `sdk/stg`; the SDK must never import `internal/`.

**Auth model** (`internal/middlewares`): two static bearer tokens map to permissions - `SERVICE_CLIENT_AT` → `SERVICE_CLIENT` (write/admin), `SDK_CLIENT_AT` → `SDK_CLIENT` (SDK read via `/sdk/{key}` routes and the two listings; the SDK sends it via `WithToken`). `Authorization` reads the `Authorization` header and stores the resolved client name in the request context (`internal/ctxutils`); `CheckPermission` gates the handler on it. Login sessions are a JWT cookie (`internal/authutils`) issued by `/auth` and checked by `RequireLogin`, `RequireServiceOrLogin` and `RequireReaderOrLogin`. `middlewares.Authentication` is not used by any route.

**Cross-cutting packages (`internal/`):** `ctxlog` (slog logger carried in context, injected by `middlewares.Logger`), `ctxutils` (typed context get/set), `errorutils` (typed errors; handlers answer through `WriteHTTP`, which hides unknown errors behind a 500, and read bodies with `DecodeJSON`), `jsonfile` (atomic writes; repositories hold the lock), `mongodb` (`Connect` and index helpers; `mongodbtest.NewDatabase` gives tests a throwaway database).

## HTTP reference

- Manual request collection (Bruno): `.bruno/` (setup in `.bruno/README.md`). Update the matching request when an endpoint changes.
- Runnable examples: `examples/featureflag/main.go`, `examples/contenthub/main.go` (steps in `examples/README.md`).
- User guide: static HTML in `site/`, the only folder published to GitHub Pages (`.github/workflows/pages.yml`). Update the matching page when behavior changes.
- `docs/specs/` holds design specs; they are not published. Specs `001`–`003` are a record of decisions at the time they were written. New implementation specs are a pair: `docs/specs/NNN-slug.md` (contracts and implementation details) and `docs/specs/NNN-slug.feature` (BDD). The shared agent workflow lives in `.agents/`: write specs with `/spec`, implement with `/implement-spec`, and generate Go tests from the `.feature` with `/spec-tests`. Usage: `usage-ai.md`.
