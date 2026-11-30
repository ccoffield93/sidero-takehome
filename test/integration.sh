#!/usr/bin/env bash

set -euo pipefail

# Confirm that both required command-line tools are available before starting.
if ! command -v go >/dev/null 2>&1; then
	echo "Error: go is required to run this integration test." >&2
	exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
	echo "Error: curl is required to run this integration test." >&2
	exit 1
fi

# Use port 8080 by default, or accept a valid port as the first argument.
port="${1:-8080}"
if [[ ! "$port" =~ ^[0-9]+$ ]] || (( port < 1 || port > 65535 )); then
	echo "Error: port must be between 1 and 65535." >&2
	exit 1
fi

# Resolve repository paths and create temporary storage for the application binary.
repo_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp_dir="$(mktemp -d)"
server_pid=""

# Stop the application and remove temporary files when the script exits.
cleanup() {
	if [[ -n "$server_pid" ]]; then
		kill "$server_pid" 2>/dev/null || true
		wait "$server_pid" 2>/dev/null || true
		server_pid=""
	fi
	rm -rf -- "$tmp_dir"
}

# Ensure the server is cleaned up on normal exit and interrupt signals.
trap cleanup EXIT
trap 'echo; exit 130' INT
trap 'exit 143' TERM

# Build the Go application into the temporary directory.
binary="$tmp_dir/fibonacci"
if ! (cd "$repo_dir" && GO111MODULE=off go build -o "$binary" ./fibonacci); then
	echo "Error: failed to build the Fibonacci application." >&2
	exit 1
fi

# Start the server in the background and save its process ID for cleanup.
"$binary" --port "$port" &
server_pid=$!

# Wait for the server to become available before prompting for input.
ready=false
for _ in {1..50}; do
	if curl --silent --output /dev/null "http://127.0.0.1:$port/fibonacci"; then
		ready=true
		break
	fi
	sleep 0.1
done

if [[ "$ready" != true ]]; then
	echo "Error: application did not start on port $port." >&2
	exit 1
fi

# Display connection information and begin the interactive prompt.
echo "Fibonacci server running at http://127.0.0.1:$port/fibonacci"
echo "Press CTRL+C to stop the server."

# Read integers repeatedly, then send each value to the Fibonacci API.
while true; do
	if ! read -r -p "Enter a number (n): " number; then
		echo
		exit 0
	fi

	if [[ ! "$number" =~ ^-?[0-9]+$ ]]; then
		echo "Error: enter an integer."
		continue
	fi

	curl --silent --show-error \
		-H "Content-Type: application/json" \
		-d "{\"n\":$number}" \
		"http://127.0.0.1:$port/fibonacci"
	echo

	if ! kill -0 "$server_pid" 2>/dev/null; then
		echo "Error: the application stopped unexpectedly."
		exit 1
	fi
done
