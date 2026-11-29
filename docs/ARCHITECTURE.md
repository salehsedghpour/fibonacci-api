# Architecture

## Packages

```
main    -> internal/config
main    -> compose
compose -> internal/handler
compose -> internal/domain (routes)
```

- `main`: loads the config, builds the logger and the HTTP server, and stops it on a signal.
- `compose`: registers the routes and adds request logging.

## Shutdown

1. SIGINT or SIGTERM arrives. A second signal now kills the process at once.
2. `srv.Shutdown` stops new connections and waits for open requests, up to `FIBONACCI_SHUTDOWN_TIMEOUT`.
3. The process exits 0, or 1 if the timeout passes.
