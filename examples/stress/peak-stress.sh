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
# run http-service with default settings, with GOGC=100
echo "Running http-service with default settings (GOGC=100, GOMEMLIMIT=unlimited)"
taskset -c 0-3 ./http-service/http-service &
SERVER_PID=$!

# wait for the server to start up
sleep 5

taskset -c 4-5 ./tools/go-wrk ${ARGS} | tail -n 17

# Kill server
kill $SERVER_PID || true && sleep 3

#############################################################################
# run http-service with GOMEMLIMIT=12G and GOGC=off
echo "Running http-service with settings (GOMEMLIMIT=12G and GOGC=off)"
GOGC=-1 GOMEMLIMIT=12000000000 taskset -c 0-3 ./http-service/http-service &
SERVER_PID=$!

# wait for the server to start up
sleep 5

taskset -c 4-5 ./tools/go-wrk ${ARGS} | tail -n 17

# Kill server
kill $SERVER_PID || true && sleep 3

#############################################################################
echo "Running http-service with settings (GOMEMLIMIT=12G and GC_ADAPTIVE=on)"
GOMEMLIMIT=12000000000 GC_ADAPTIVE=on GC_ADAPTIVE_DEBUG=on GODEBUG=gctrace=0 taskset -c 0-3 ./http-service/http-service &
SERVER_PID=$!

# wait for the server to start up
sleep 5

taskset -c 4-5 ./tools/go-wrk ${ARGS} | tail -n 17

# Kill server
kill $SERVER_PID || true
