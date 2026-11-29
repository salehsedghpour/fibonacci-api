# Decisions

## Timeouts and shutdown

| case | behavior | why |
|---|---|---|
| client too slow to send the request or read the response (`FIBONACCI_REQUEST_TIMEOUT`) | the connection is closed | a slow client cannot hold the server |
| SIGINT or SIGTERM | open requests finish, up to `FIBONACCI_SHUTDOWN_TIMEOUT` (5s) | `docker stop` waits 10s, so the stop is clean |
| second signal | the process exits at once | you can always stop it |

No readiness endpoint or drain delay. They only help behind a load balancer, and requests are short.

## Other decisions

- Stdlib only at runtime.
- Logs use `log/slog` with JSON output.
  - Talos has `tools/loglinter`. It disallows slog except at compatibility boundaries and points to zap.
  - Here slog is a deliberate choice for a small standalone service.
  - If the service needs zap later, `zapslog` is the bridge.
- testify in tests only, the same style as Sidero's repos.
- Config is env vars only. This is an API, not a CLI.
- Layout with `compose` and a service layer. The service comes with the fibonacci endpoint.
- No mocks. The service is pure, so tests use the real one. Add mocks when there is an outside client, like a database or an HTTP API.
