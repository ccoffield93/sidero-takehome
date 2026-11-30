# Fibonacci Web Service

A small Go HTTP service that returns a Fibonacci number for a given 1-indexed
position.

## Requirements

- Go (version declared in [`fibonacci/go.mod`](./fibonacci/go.mod))
- `curl` for the interactive integration script

## Run the service

From the repository root:

```bash
cd fibonacci
go run . --port 8080
```

The `--port` option is optional and defaults to `8080`. For example, start the
service on port `9090` with:

```bash
go run . --port 9090
```

The service listens on all network interfaces at the selected port. Stop it
with Ctrl+C.

## API

### `GET /fibonacci?n=<position>`

Pass the required integer query parameter `n`. Positions are 1-indexed:
`n=1` returns `0`, `n=2` returns `1`, and `n=5` returns `3`. Supported
positions are from `1` through `94`, inclusive.

Example request:

```bash
curl "http://localhost:8080/fibonacci?n=5"
```

Successful response:

```json
{"result":"3"}
```

The result is encoded as a JSON string to preserve the precision of large
`uint64` values. A missing or non-integer `n`, or a position outside the
supported range, returns HTTP `400` with a JSON `error` field. Requests using
a method other than `GET` return HTTP `405`.

## Tests

Run the Go unit tests from the application directory:

```bash
cd fibonacci
go test ./...
```

Run the interactive integration script from the repository root:

```bash
./test/integration.sh
```

The script builds and starts the service, then prompts for integer positions
and prints each API response. It defaults to port `8080`; pass a port as its
first argument to choose another one:

```bash
./test/integration.sh 9090
```

Press Ctrl+C to stop the service and exit the script.
