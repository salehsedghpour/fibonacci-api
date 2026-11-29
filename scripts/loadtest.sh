#!/usr/bin/env bash
# sends GET requests to a running server and prints a vegeta report
set -euo pipefail

VEGETA_VERSION=v12.13.0
URL="${URL:-http://127.0.0.1:8080}"
RATE="${RATE:-200}"
DURATION="${DURATION:-10s}"

# vegeta would only report connection errors, so check the server first
if ! curl -fs -o /dev/null "$URL/healthz"; then
  echo "server is not running at $URL, start it with make run" >&2
  exit 1
fi

echo "GET $URL/api/v1/fibonacci?n=1000" |
  go run github.com/tsenart/vegeta/v12@"$VEGETA_VERSION" attack -rate="$RATE" -duration="$DURATION" |
  go run github.com/tsenart/vegeta/v12@"$VEGETA_VERSION" report
