#!/usr/bin/env bash
set -euo pipefail

#############################################################################
ARGS="-c=50 -d=120 http://localhost:8888/ping"

echo "pressure args: $ARGS"

#############################################################################
# build http-service, which is a simple HTTP server that exposes the GC adaptive throughput metric to Prometheus.
./http-service/build.sh
# prepare go-wrk and vegeta tools.
./tools/prepare-tools.sh

#############################################################################
echo "Running http-service with settings (GOMEMLIMIT=12G and GC_ADAPTIVE=on)"
GOMEMLIMIT=12000000000 GC_ADAPTIVE=on GC_ADAPTIVE_DEBUG=on GODEBUG=gctrace=0 taskset -c 0-3 ./http-service/http-service &
SERVER_PID=$!

# wait for the server to start up
sleep 5

echo "start go-wrk test(duration = 120 seconds):"

taskset -c 4-5 ./tools/go-wrk ${ARGS} | tail -n 17

##############################################################################
echo "start vegeta attack low request test(duration = 10 minutes):"

taskset -c 4-5 ./tools/vegeta attack -targets=./tools/targets.txt -rate=20 -duration=10m >/dev/null

##############################################################################
echo "start vegeta attack idle request test(duration = 10 minutes):"

taskset -c 4-5 ./tools/vegeta attack -targets=./tools/targets.txt -rate=2 -duration=10m >/dev/null

# Kill server
kill $SERVER_PID || true
