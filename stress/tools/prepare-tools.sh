#!/usr/bin/env bash

set -euo pipefail

# Enter the directory where this script resides
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
pushd "$SCRIPT_DIR" >/dev/null

# If both tools already exist in current directory, exit immediately
if [[ -x "./go-wrk" && -x "./vegeta" ]]; then
    # echo "go-wrk and vegeta already exist in current directory, nothing to do."
    popd >/dev/null
    exit 0
fi

# Ensure Go toolchain is available
if ! command -v go >/dev/null 2>&1; then
    echo "Error: 'go' command not found. Please install Go first." >&2
    popd >/dev/null
    exit 1
fi

GOBIN_DIR="$(go env GOPATH)/bin"

# Install go-wrk if missing in current directory
if [[ ! -x "./go-wrk" ]]; then
    echo "Installing go-wrk via 'go install'..."
    go install github.com/tsliwowicz/go-wrk@latest
    if [[ ! -x "${GOBIN_DIR}/go-wrk" ]]; then
        echo "Error: go-wrk was not found in \"${GOBIN_DIR}\" after installation." >&2
        popd >/dev/null
        exit 1
    fi
    cp "${GOBIN_DIR}/go-wrk" ./go-wrk
    chmod +x ./go-wrk
    echo "go-wrk downloaded to current directory."
fi

# Install vegeta if missing in current directory
if [[ ! -x "./vegeta" ]]; then
    echo "Installing vegeta via 'go install'..."
    go install github.com/tsenart/vegeta/v12@latest
    if [[ ! -x "${GOBIN_DIR}/vegeta" ]]; then
        echo "Error: vegeta was not found in \"${GOBIN_DIR}\" after installation." >&2
        popd >/dev/null
        exit 1
    fi
    cp "${GOBIN_DIR}/vegeta" ./vegeta
    chmod +x ./vegeta
    echo "vegeta downloaded to current directory."
fi

echo "Done."

# Return to original directory
popd >/dev/null
