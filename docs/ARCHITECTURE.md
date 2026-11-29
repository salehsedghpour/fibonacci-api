# Architecture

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
