#!/usr/bin/env bash
set -euo pipefail

# build http-service, which is a simple HTTP server that exposes the GC adaptive throughput metric to Prometheus.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
pushd "$SCRIPT_DIR" >/dev/null

go build -o http-service

popd >/dev/null
