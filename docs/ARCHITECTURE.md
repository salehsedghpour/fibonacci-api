# Architecture

See also: [Decisions](DECISIONS.md), [Discussion](DISCUSSION.md), [README](../README.md).

## Packages

```
main    -> internal/config
main    -> compose
compose -> internal/config
compose -> internal/handler
compose -> internal/domain (routes)
compose -> internal/service
compose -> api (spec)
internal/handler -> internal/service
internal/handler -> internal/domain (errors)
internal/service -> internal/domain (errors)
```

- `main`: loads the config, builds the logger and the HTTP server, and stops it on a signal.
- `compose`: builds the service and handlers, registers the routes, and adds request logging.

## Request flow

1. The handler parses `n` and `format`.
2. The service checks the limits and computes the numbers.
3. The handler writes JSON, or problem+json for an error.
4. The middleware logs the method, path, status and duration.

## Shutdown

1. SIGINT or SIGTERM arrives. A second signal now kills the process at once.
2. `srv.Shutdown` stops new connections and waits for open requests, up to `FIBONACCI_SHUTDOWN_TIMEOUT`.
3. The process exits 0, or 1 if the timeout passes.

The reasons for these timeouts are in [DECISIONS.md](DECISIONS.md#timeouts-and-shutdown).

## Repository layout

| path | holds |
|---|---|
| `cmd/fibonacci-api` | `main.go`, `compose.go` and `middleware.go` |
| `internal/config` | config from environment variables |
| `internal/domain` | route paths and errors |
| `internal/handler` | one file per handler, and `docs.html` for Swagger UI |
| `internal/service` | the Fibonacci logic |
| `api` | the embedded OpenAPI spec |
| `test/functional.sh` | curl tests against the binary and the container |
| `scripts/loadtest.sh` | the load test |
| `Dockerfile` | the container image |
| `.github/workflows` | `ci.yml` and `release.yml` |
| `docs` | these documents |

## CI and release

On every push (`ci.yml`):

- `lint`: golangci-lint, then `make check-go-version`
- `test`
- `functional`

On a `v*` tag (`release.yml`):

- build amd64 and arm64 images
- push them to ghcr.io
