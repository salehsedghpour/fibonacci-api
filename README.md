# fibonacci-api

An HTTP API that returns the first n Fibonacci numbers as JSON.

## Build and test

You need Go (the version is in `go.mod`) and make.

```sh
make build   # writes bin/fibonacci-api
make test
make cover   # writes coverage.out and prints the total
make lint    # uses the golangci-lint version in .golangci-lint-version
```

## Run

```sh
make run
```

In a second terminal:

```sh
$ curl localhost:8080/healthz
ok
```

## Configuration

| env | default | meaning |
|---|---|---|
| `FIBONACCI_ADDR` | `:8080` | address to listen on |
| `FIBONACCI_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `FIBONACCI_REQUEST_TIMEOUT` | `10s` | max time to read a request and write the response |
| `FIBONACCI_SHUTDOWN_TIMEOUT` | `5s` | max time to wait for open requests on stop |

A bad value is an error. The server prints it and exits 1.

## Tests

| kind | covers | run |
|---|---|---|
| unit | config, handlers | `make test` |
| integration | routes and logging over real HTTP (`httptest.NewServer`) | `make test` |
