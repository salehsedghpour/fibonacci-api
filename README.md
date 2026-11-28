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
