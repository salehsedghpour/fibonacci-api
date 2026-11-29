#!/usr/bin/env bash
# runs the same checks against the binary and the container
set -euo pipefail

BINARY_URL=http://127.0.0.1:18080
CONTAINER_URL=http://127.0.0.1:18081
CONTAINER=fibonacci-api-functional

cleanup() {
  kill "${binary_pid:-}" 2>/dev/null || true
  docker rm --force "$CONTAINER" >/dev/null 2>&1 || true
}
trap cleanup EXIT

# --retry-all-errors: the docker port proxy can reset the connection before the app listens
wait_ready() {
  curl -fs -o /dev/null --retry 30 --retry-all-errors --retry-delay 1 "$1/healthz" ||
    { echo "FAIL $1 did not become ready"; exit 1; }
}

# check <url> <path> <status> <content type> <body>
check() {
  local url=$1 path=$2 want_status=$3 want_type=$4 want_body=$5
  local body status type
  body=$(curl -sS -w '\n%{http_code} %{content_type}' "$url$path")
  read -r status type <<<"${body##*$'\n'}"
  body=${body%$'\n'*}
  body=${body%$'\n'}
  if [[ $status != "$want_status" || $type != "$want_type"* || $body != "$want_body" ]]; then
    echo "FAIL $path"
    echo "  want: $want_status $want_type $want_body"
    echo "  got:  $status $type $body"
    exit 1
  fi
  echo "ok   $path"
}

run_checks() {
  local url=$1
  check "$url" '/api/v1/fibonacci?n=5' 200 application/json '[0,1,1,2,3]'
  check "$url" '/api/v1/fibonacci?n=-1' 400 application/problem+json \
    '{"type":"about:blank","title":"Bad Request","status":400,"detail":"n must not be negative"}'
  check "$url" '/api/v1/fibonacci?n=1001' 400 application/problem+json \
    '{"type":"about:blank","title":"Bad Request","status":400,"detail":"n is too large: max is 1000"}'
  check "$url" '/api/v1/fibonacci?n=5&format=string' 200 application/json '["0","1","1","2","3"]'
  check "$url" '/healthz' 200 text/plain ok
}

echo "binary"
FIBONACCI_ADDR=127.0.0.1:18080 bin/fibonacci-api >/dev/null &
binary_pid=$!
wait_ready "$BINARY_URL"
run_checks "$BINARY_URL"

echo "container"
docker run -d --name "$CONTAINER" -p 127.0.0.1:18081:8080 fibonacci-api >/dev/null
wait_ready "$CONTAINER_URL"
run_checks "$CONTAINER_URL"

docker stop "$CONTAINER" >/dev/null
exit_code=$(docker inspect -f '{{.State.ExitCode}}' "$CONTAINER")
if [[ $exit_code != 0 ]]; then
  echo "FAIL docker stop: want exit code 0, got $exit_code"
  exit 1
fi
echo "ok   docker stop exits with code 0"
