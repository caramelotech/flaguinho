# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Flaguinho is a feature-flag / feature-toggle service written in Go (stdlib `net/http`). It exposes two independent domains with different CAP trade-offs:

- **Feature Flag (AP)** — SDK caches flags in memory and refreshes them via periodic HTTP polling; the app always gets an answer even during network failures (eventual consistency).
- **Content Hub (CP)** — dynamic content served by the API with strong consistency (always the freshest value). The Go SDK polls into a cache, so its reads are eventually consistent.

The repo ships both the **server** (`cmd/`, `internal/`) and the **client SDKs** (`sdk/`) that applications import via `go get github.com/caramelotech/flaguinho/sdk`. The SDK is its own Go module (`sdk/go.mod`, no external dependencies, Go 1.26+); the root module uses it through a `replace`. SDK versions are tagged `sdk/vX.Y.Z`.

## Commands

```sh
go run ./cmd/flaguinho                 # run the server (listens on :3000, or PORT)
go build -v ./...            # build everything
go test ./... --race         # server tests (matches CI)
go -C sdk test ./... --race  # SDK tests: ./... at the root does not include them
go test ./internal/featureflag -run TestName   # single package / single test
docker-compose up -d         # full stack: app + MongoDB + mongo-express (:8081)
make ci                      # run the same validations as CI locally (fmt, test, build, govulncheck)
```

CI (`.github/workflows/ci.yml`, Go version from `go.mod`) runs on pull requests and pushes to `main`/`master`/`develop`: `gofmt` check, `go test ./... --race`, `go build`, `govulncheck`. On push to `main` it additionally builds/pushes the Docker image, tagged `caramelotech/flaguinho:{short commit sha}` and `latest`.

`loadtest` is a manual load test against a running server (`go run ./loadtest`): it reads flags through the SDK while toggling one of them, and exits with 1 on read errors or stale values.

MongoDB tests run only when `MONGODB_TEST_URI` is set (CI sets it); with `make infra-up`: `MONGODB_TEST_URI=mongodb://admin:password@localhost:27017 go test ./...`.

## Runtime prerequisites & gotchas

- **Required env vars** (validated by `cleanenv` in `internal/env/env.go`, `env-required`): `SECRET_KEY`, `SERVICE_CLIENT_AT`, `SDK_CLIENT_AT`. The server `log.Fatal`s at startup if any is missing. Note the README's `.env` sample omits the first two — `docker-compose.yml` supplies all of them.
- **`REPOSITORY_TYPE`** selects the persistence backend: `jsonfile` (default in code) writes to `data/*.json` under the CWD (git-ignored; files left in the CWD by older versions are moved there at startup); `mongodb` (used by docker-compose) requires `MONGODB_URI` and `MONGODB_NAME`. Any other value stops the startup.
- **Auth middleware is currently disabled at the top level.** `internal/app.NewRouter` wraps every route with `middlewares.Logger` only. Per-route auth still applies where handlers wrap themselves — see below.

## Architecture

Request flow: `cmd/flaguinho/main.go` → `internal/app.NewRouter` registers the route map of each domain on a single `http.ServeMux` using Go 1.22 method+path patterns (e.g. `PATCH /featureflag/{project}`, `GET /featureflag/{project}/sdk/{key}`).

Every route is also served under `/v1`. `internal/health` owns `/ping`, `/ready` and `/metrics` (`expvar`, fed by `middlewares.Logger`).

Each domain (`internal/featureflag`, `internal/contenthub`) follows the same layering:

- `*_handle.go` — HTTP handlers; owns its route table and URL prefix. Admin routes in both domains are wrapped with `middlewares.RequireServiceOrLogin`, except the routes the SDKs read (`GET /featureflag/{project}/all`, `GET /contenthubs`, `GET /contenthub/sdk/{key}`), which use `middlewares.RequireReaderOrLogin` to also accept `SDK_CLIENT_AT`; only the flag SDK route (`/featureflag/{project}/sdk/{key}`) uses `middlewares.Authorization` + `middlewares.CheckPermission(...)`.
- `*_service.go` — business logic; depends on an `Adapter` (repository) interface and an `Auditor` interface, not concretions.
- `*_repository.go` (jsonfile) and `*_repository_mongodb.go` (MongoDB) — two implementations of the same `Adapter` interface (`*_interfaces.go`). Mock impls (`*_mock_test.go`) back the tests.
- `*_dto.go` / `*_fields.go` / `*.go` (Entity) — DTO ↔ domain conversion (`ToDomain` / `DtoFromDomain`) keeps wire format decoupled from the domain entity.

**Dependency wiring** lives in `internal/app/`:
- `container_repository.go` — `NewRepositoryContainer()` (jsonfile) vs `NewRepositoryContainerMongodb(client, name)`.
- `container_service.go` — builds `Service`s from the repository container + auditors.

**Updates via polling:**
- There is no server-push channel — flag changes are picked up by the SDK on its next poll. The service layer just persists to the repository on create/update; there is no pub/sub or SSE.
- The SDK (`sdk/featureflag/sdk.go`) on startup fetches all flags over HTTP into an in-memory map, then `Listen` runs a ticker (`sdk/internal/poll`, interval set by `WithEventualConsistency`) that re-fetches all flags and replaces the whole map, so flags deleted on the server also leave the cache; on error it keeps the last map. `Listen` blocks until its context is cancelled, so it's typically run in a goroutine.

**Strategy evaluation** (percentage / session-based rollout, only for active flags: `active: false` turns the flag off for everyone) is shared logic used both server-side (`Entity.SetStrategy`) and in the SDK (`Flag.ValidateStrategy` / `Balancer` / `Increment`). The strategy types and evaluation live only in `sdk/stg` (including Content Hub's `BalancerStrategy` / `SessionsStrategies`); `internal/strategy` aliases them and adds the DTO. The server may import `sdk/stg`; the SDK must never import `internal/`.

**Auth model** (`internal/middlewares`): two static bearer tokens map to permissions — `SERVICE_CLIENT_AT` → `SERVICE_CLIENT` (write/admin), `SDK_CLIENT_AT` → `SDK_CLIENT` (SDK read via `/sdk/{key}` routes and the two listings; the SDK sends it via `WithToken`). `Authorization` reads the `Authorization` header and stores the resolved client name in the request context (`internal/ctxutils`); `CheckPermission` gates the handler on it. `Authentication` is a separate cookie/JWT path (`internal/authutils`) used by `/auth`.

**Cross-cutting packages (`internal/`):** `ctxlog` (slog logger carried in context, injected by `middlewares.Logger`), `ctxutils` (typed context get/set), `errorutils` (typed errors; handlers answer through `WriteHTTP`, which hides unknown errors behind a 500, and read bodies with `DecodeJSON`), `jsonfile` (atomic writes; repositories hold the lock), `mongodb` (`Connect` and index helpers; `mongodbtest.NewDatabase` gives tests a throwaway database).

## HTTP reference

- Manual request collection (Bruno): `.bruno/` (setup in `.bruno/README.md`). Update the matching request when an endpoint changes.
- Runnable examples: `examples/featureflag/main.go`, `examples/contenthub/main.go` (steps in `examples/README.md`).
- User guide: static HTML in `site/`, the only folder published to GitHub Pages (`.github/workflows/pages.yml`). Update the matching page when behavior changes.
- `docs/specs/` holds design specs, a record of decisions at the time they were written; they are not published.
