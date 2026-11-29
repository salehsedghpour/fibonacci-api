# fibonacci-api

An HTTP API that returns the first n Fibonacci numbers as JSON. For example, `n=5` returns `[0,1,1,2,3]`.

It is a small Go service with no runtime dependencies.

## Where to look

| you want | go to |
|---|---|
| why each choice was made | [`docs/DECISIONS.md`](docs/DECISIONS.md). Most rows are example requests, like `n=007`. The tests use the same names. |
| packages, request flow, shutdown, repository layout, CI and release | [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) |
| the algorithm choice, limitations, trade-offs, what to add in production | [`docs/DISCUSSION.md`](docs/DISCUSSION.md) |
| the API spec and Swagger UI | [`api/openapi.json`](api/openapi.json), and `/docs` on a running server |
| the code | start at [`cmd/fibonacci-api/main.go`](cmd/fibonacci-api/main.go), then [`compose.go`](cmd/fibonacci-api/compose.go). See the [repository layout](docs/ARCHITECTURE.md#repository-layout). |

## Quick start

You need:

- Go (the version is in `go.mod`)
- make
- Docker, only for `make docker` and `make functional`

Build and test:

```sh
make build   # writes bin/fibonacci-api
make test
make cover   # writes coverage.out and prints the total
make lint    # uses the golangci-lint version in .golangci-lint-version
```

### Run

```sh
make run
```

In a second terminal:

```sh
$ curl localhost:8080/healthz
ok
```

### Try it

```sh
$ curl 'localhost:8080/api/v1/fibonacci?n=5'
[0,1,1,2,3]

$ curl 'localhost:8080/api/v1/fibonacci?n=-1'
{"type":"about:blank","title":"Bad Request","status":400,"detail":"n must not be negative"}

$ curl 'localhost:8080/api/v1/fibonacci?n=100&format=string'
["0","1","1","2","3",...,"135301852344706746049","218922995834555169026"]
```

`format=string` returns the numbers as strings. Use it for values above 2^53 in JavaScript.

## API docs

Open http://localhost:8080/docs. The spec is at http://localhost:8080/openapi.json.

`/docs` loads Swagger UI from a CDN, so it needs internet.

## Configuration

| env | default | meaning |
|---|---|---|
| `FIBONACCI_ADDR` | `:8080` | address to listen on |
| `FIBONACCI_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `FIBONACCI_REQUEST_TIMEOUT` | `10s` | max time to read a request and write the response |
| `FIBONACCI_SHUTDOWN_TIMEOUT` | `5s` | max time to wait for open requests on stop |
| `FIBONACCI_MAX_N` | `1000` | largest n allowed |

A bad value is an error. The server prints it and exits 1.

## Tests

| kind | covers | run |
|---|---|---|
| unit | config, service, handlers, fuzz seeds | `make test` |
| integration | routes and logging over real HTTP (`httptest.NewServer`) | `make test` |
| functional | curl against the binary and the container, and a clean `docker stop` | `make functional` (needs Docker) |

Fuzz test and benchmark:

```sh
go test -run='^$' -fuzz=FuzzFibonacciN -fuzztime=30s ./internal/handler
go test -run='^$' -bench=. ./internal/handler
```

## Load test

Start the server with `FIBONACCI_LOG_LEVEL=warn make run`. One log line per request costs time at high rates.

In a second terminal:

```sh
make loadtest
```

Change the rate and duration with env vars:

```sh
RATE=1000 DURATION=30s make loadtest
```

The defaults are 200 requests per second for 10s. Each request uses `n=1000`, the largest n allowed by default, so it is the worst case.

vegeta runs with `go run` at the version in `scripts/loadtest.sh`, so you install nothing.

| rate | duration | p50 | p95 | p99 | max | success |
|---|---|---|---|---|---|---|
| 200/s | 10s | 1.07 ms | 1.88 ms | 13.17 ms | 46.61 ms | 100% |
| 1000/s | 10s | 0.70 ms | 1.04 ms | 22.98 ms | 66.80 ms | 100% |

Measured with vegeta v12.13.0 on an Apple M1, server with `FIBONACCI_LOG_LEVEL=warn`.

## Docker

```sh
make docker
docker run --rm -p 8080:8080 fibonacci-api
```

Set a config value with `-e`:

```sh
docker run --rm -p 8080:8080 -e FIBONACCI_MAX_N=500 fibonacci-api
```

## Release

Cut a release. On a `v*` tag, the release workflow builds amd64 and arm64 images and pushes them to `ghcr.io/salehsedghpour/fibonacci-api`.

```sh
git tag -s v1.0.0 -m v1.0.0 && git push origin v1.0.0
```

Optional: create the GitHub release page from the signed tag. This does not start a second build.

```sh
gh release create v1.0.0 --verify-tag --generate-notes
```

Run a released image:

```sh
docker run --rm -p 8080:8080 ghcr.io/salehsedghpour/fibonacci-api:v1.0.0
```

There is no `latest` tag, so pin a version.

## How the repo is maintained

- Each PR has one commit. Commit messages follow Conventional Commits.
- Each commit has `Signed-off-by` (DCO) and is signed.
- CI runs on every push: `lint`, `test` and `functional`. All three are required on `main`.
- Every version is pinned:
  - Go in `go.mod`, and in the Dockerfile tag. `make check-go-version` checks that they match.
  - golangci-lint in `.golangci-lint-version`
  - GitHub Actions by commit SHA
  - base images by digest
  - vegeta in `scripts/loadtest.sh`
  - Swagger UI in `internal/handler/docs.html`, with SRI hashes. It is updated by hand, see [DECISIONS.md](docs/DECISIONS.md#other-decisions).
- Renovate runs once a month. It puts all non-major updates in one PR.
- Images are released from `v*` tags to ghcr.io. See [Release](#release).
- The license is MIT. See [`LICENSE`](LICENSE).

## AI usage

I used AI (Claude) as a tool in this project:

- brainstorming and planning the design
- reviewing changes
- writing docs and commit messages

I made the design decisions and reviewed every change before I committed it.
