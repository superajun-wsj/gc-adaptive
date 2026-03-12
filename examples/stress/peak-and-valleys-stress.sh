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

###############################################################################
echo "peak and valley test: "
# =========Parameters=========
BASE_QPS=1000 # Baseline QPS
AMPLITUDE=900 # Amplitude of the sine wave
PERIOD=180    # Period of one cycle (seconds)
STEP=5        # One sampling point every STEP seconds
DURATION=1800 # Total test duration (seconds)

start_ts=$(date +%s)
t=0

while [ $t -lt $DURATION ]; do
  # Calculate current elapsed time (seconds)
  now=$(date +%s)
  t=$((now - start_ts))

  # Use awk to compute the sine wave (bash does not support trigonometric functions)
  rate=$(awk -v base="$BASE_QPS" \
    -v amp="$AMPLITUDE" \
    -v t="$t" \
    -v period="$PERIOD" '
    BEGIN {
      pi = 3.1415926
      v = base + amp * sin(2 * pi * t / period)
      if (v < 1) v = 1
      printf("%d\n", v)
    }')

  printf "[t=%4ds] rate=%d\n" "$t" "$rate"

  taskset -c 4-5 ./tools/vegeta attack -rate="$rate" -duration="${STEP}s" -targets="./tools/targets.txt" >/dev/null

done

# Kill server
kill $SERVER_PID || true
