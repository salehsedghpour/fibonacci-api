# Discussion

See also: [Decisions](DECISIONS.md), [Architecture](ARCHITECTURE.md), [README](../README.md).

## Algorithm

- The loop does n-2 additions for n >= 2, one for each value after F(1). The API returns all n values, so any method must produce each one.
- Each addition costs time in line with the number of digits. The n=1000 list has 104,542 digits in total, so the output size sets the cost, not the number of steps.
- Plain recursion makes about 2 * F(n+1) calls for F(n). F(50) alone needs 40,730,022,147 calls.
- Memoized recursion also does n-2 additions. It builds the same list as the loop, with more code and a call depth of n.
- Fast doubling and matrix power compute one F(n) with O(log n) multiplications. They do not give the values in between, and the API returns all of them.
- Binet's formula with float64 gives a wrong value from F(71).
- Most of the time goes to JSON encoding, not to the additions. At n=100,000 the compute takes about 0.1 s and compute plus JSON about 34 s (see [Large numbers](DECISIONS.md#large-numbers)).

## Limitations

- JavaScript reads JSON numbers as float64, so integers above 2^53 = 9007199254740992 may change. F(79) = 14472334024676221 is the first value above it, and JavaScript reads it as 14472334024676220. So with `format=number`, a JavaScript client gets wrong values from n=80. `format=string` keeps them exact.
- `/docs` needs internet to load Swagger UI. The API and `/openapi.json` work offline.
- ServeMux writes its own 404 (unknown path) and 405 (wrong method, with an `Allow` header) as `text/plain`, not problem+json.
- `WriteTimeout` makes writes fail and closes the connection, but the handler runs until it returns. The loop does not check `r.Context()`. The log still shows status 200.
- Config only checks that `FIBONACCI_MAX_N` is positive. There is no upper bound. The response size grows with n² (10.5 MB at n=10,000, 1 GB at n=100,000), and the time grows much faster (73 ms at n=10,000, 34 s at n=100,000). `json.Encoder` builds the whole response in memory before it writes. A much larger limit needs streaming JSON, a context check in the loop, and a limit on concurrent requests.

## Trade-offs

- A service layer and `compose.go` over one handler file: it is the layout I use at work and easy to extend, but it has more files than one endpoint needs.
- `log/slog` over zap: no runtime dependency, but it is not the Talos style, which uses zap.
- Swagger UI from a CDN with SRI over embedded assets: small binary, but `/docs` needs internet.
- arm64 built under QEMU over cross-compiling: no Dockerfile change, but slow release builds.
- Env-only config over flags: simple for containers, but no `-h`.
- No readiness endpoint: less code, but a load balancer cannot drain the server before it stops.
- An OpenAPI spec written by hand over a generated one: no generator dependency, and a test checks the paths, but the schemas can drift.

## In production

- Add a readiness endpoint and a delay before `Shutdown`. Then a load balancer stops sending traffic before the server stops.
- Add metrics: request count, latency and status per route.
- Add rate limiting per client, or a limit on concurrent requests.
- Sign the images with cosign and attach an SBOM.
- Add a Kubernetes manifest with CPU and memory limits and probes on `/healthz`.
