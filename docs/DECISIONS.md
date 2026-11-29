# Decisions

See also: [Architecture](ARCHITECTURE.md), [Discussion](DISCUSSION.md), [README](../README.md).

Most tables are keyed by an example request, like `n=007`. The `TestGet` cases in `internal/handler/fibonacci_test.go` use the same names as the Input table. Search for a row's request to find its test.

## Input

| request | response | why |
|---|---|---|
| `n=5` | `200 [0,1,1,2,3]` | the first n numbers, starting at F(0) |
| `n=0` | `200 []` | an empty list, not null |
| `n=-1` | `400 n must not be negative` | there is no sequence for a negative n |
| `n=+5` | `400 n must be an integer` | in a query, `+` is a space, so the server gets `" 5"`, which is not a number. A literal plus (`n=%2B5`) gives `n must be a plain decimal number` |
| `n=007` | `400 n must be a plain decimal number` | one spelling per number. The check is `strconv.Itoa(n) == raw` |
| `n=-0` | `400 n must be a plain decimal number` | same check |
| `n=abc` | `400 n must be an integer` | not a number |
| `n=5&n=5` | `400 n must be given once` | no guessing which value is meant |
| no query | `400 n is required` | there is no default |
| `n=1001` | `400 n is too large: max is 1000` | the limit is `FIBONACCI_MAX_N`. It is checked before any work |

## Large numbers

| request | response | why |
|---|---|---|
| `n=94` | the last value is F(93) = 12200160415121876738 | the largest value that fits in uint64 |
| `n=95` | the last value is F(94) = 19740274219868223167 | it does not fit in uint64. The service uses `math/big` for every value, so there is no overflow |
| `n=80` | F(79) = 14472334024676221 is a JSON number | it is above 2^53 = 9007199254740992, so JavaScript loses precision |
| `n=80&format=string` | the same values as strings | a string keeps every digit |

Rough cost of `math/big` plus `encoding/json`, one-off runs on an Apple M1:

| n | compute | compute + JSON | response |
|---|---|---|---|
| 1,000 | 0.1 ms | 1 ms | 0.1 MB |
| 10,000 | 1 ms | 73 ms | 10.5 MB |
| 20,000 | 2 ms | 327 ms | 42 MB |
| 50,000 | 12 ms | 4.5 s | 261 MB |
| 100,000 | 114 ms | 34 s | 1 GB |

`BenchmarkFibonacci` (n=1000 through the handler, warm) gives about 0.5 ms on the same machine.

`FIBONACCI_MAX_N` is the only limit. The cost depends only on n.

## API shape

| request | response | why |
|---|---|---|
| `n=5` | `200 [0,1,1,2,3]` | a bare array. An envelope adds nothing for one list |
| `n=-1` | `400` with `application/problem+json` | RFC 9457. It is a standard error format and clients know it |

## Timeouts and shutdown

| case | behavior | why |
|---|---|---|
| client too slow to send the request or read the response (`FIBONACCI_REQUEST_TIMEOUT`) | the connection is closed | a slow client cannot hold the server |
| SIGINT or SIGTERM | open requests finish, up to `FIBONACCI_SHUTDOWN_TIMEOUT` (5s) | `docker stop` waits 10s, so the stop is clean |
| second signal | the process exits at once | you can always stop it |

No readiness endpoint or drain delay. They only help behind a load balancer, and requests are short.

## Container

- The image uses distroless `static-debian13:nonroot`. It has no shell and no package manager, and it runs as user 65532. The image is 3.5 MB compressed (the pull size) and 15.5 MB on disk.
- `CGO_ENABLED=0` makes a static binary, so it runs on distroless static.
- Base images are pinned by tag and digest. Renovate updates the digests.
- There is no `USER` line. The image already uses the number 65532, so Kubernetes `runAsNonRoot` can check it. A name like `nonroot` would fail that check.
- There is no `HEALTHCHECK`. The image has no shell or curl. The orchestrator probes `/healthz`.
- `make check-go-version` runs in CI. Renovate does not keep the `go` line in `go.mod` and the Dockerfile tag in step.

## Release

- Images are built only from a `v*` tag, never from every push.
- Tags are `vX.Y.Z`, `vX.Y` and `vX`. There is no `latest`, so users pin a version.
- amd64 and arm64 come from the same Dockerfile. arm64 builds under QEMU. It is slow, but it needs no Dockerfile change, and releases are rare.
- The workflow uses `GITHUB_TOKEN` with `packages: write`, so there are no secrets to manage.

## Other decisions

- The binary uses only the Go standard library. There are no runtime dependencies to update or check for security problems.
- Logs use `log/slog` with JSON output.
  - Talos has `tools/loglinter`. It disallows `log/slog` imports unless they are allowlisted, and its other checks are for zap.
  - Here slog is a deliberate choice for a small standalone service with no runtime dependencies.
  - If the service needs zap later, `zapslog` is the bridge.
- Tests use testify (`require`), the same style as Sidero's repos. It is a test-only dependency, so the binary does not include it.
- There is no Kubernetes manifest. The service ships as a container image. Limits and probes depend on the cluster. [In production](DISCUSSION.md#in-production) lists a manifest as a next step.
- Config comes only from environment variables. This is a server, not a command line tool, and containers set env vars easily.
- `compose.go` builds the service and handlers and registers the routes. The service holds the Fibonacci logic, and the handler only reads the request and writes the response. So each part can be tested alone.
- There are no mocks. The service has no outside calls and is fast, so handler tests use the real one. Mocks make sense when there is an outside client, like a database or an HTTP API.
- There is no `http.TimeoutHandler`. It does not stop the handler. It only stops waiting and sends an HTML 503, so the CPU and memory are still used. `FIBONACCI_MAX_N` is what keeps each request short.
- There is no cache. Most of the time goes to JSON encoding, not to the additions. A useful cache would have to store the encoded response for every n, and that needs a lot of memory.
- The spec is written by hand in `api/openapi.json` and embedded in the binary. A test checks that every documented path is served.
- Swagger UI comes from jsDelivr with an exact version and SRI hashes. The binary stays small and has no web assets to update. The browser refuses the files if they change.
- Renovate does not update the Swagger UI version, because the hashes must change with it. To update by hand: change the version in `internal/handler/docs.html`, then run these two commands and paste the new hashes.

  ```sh
  curl -sL https://cdn.jsdelivr.net/npm/swagger-ui-dist@<version>/swagger-ui.css | openssl dgst -sha384 -binary | openssl base64 -A
  curl -sL https://cdn.jsdelivr.net/npm/swagger-ui-dist@<version>/swagger-ui-bundle.js | openssl dgst -sha384 -binary | openssl base64 -A
  ```

- vegeta runs the load test with `go run` at a pinned version, so it is not a module dependency. The load test is not in CI, because shared CI runners give noisy numbers.
