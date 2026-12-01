# Fibonacci Web Service

A small Go HTTP service that returns the first `n` Fibonacci numbers, starting
with `F(1)=0`.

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

### `GET /fibonacci?n=<count>`

Pass the required integer query parameter `n`. The response contains the first
`n` values, starting at `F(1)=0`; for example, `n=5` returns `[0, 1, 1, 2, 3]`.
Supported sequence lengths are from `1` through `94`, inclusive.

Example request:

```bash
curl "http://localhost:8080/fibonacci?n=5"
```

Successful response:

```json
{"result":[0,1,1,2,3],"resultStr":["0","1","1","2","3"]}
```

`result` contains JSON integers. `resultStr` contains the exact decimal string
for each corresponding value, in the same order. Use `resultStr` if your
client's numeric type cannot exactly represent large integers (for example,
JavaScript numbers above `2^53 - 1`).

A missing or non-integer `n`, or a sequence length outside the supported
range, returns HTTP `400` with a JSON `error` field. Requests using a method
other than `GET` return HTTP `405`.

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

The script builds and starts the service, then prompts for sequence lengths
and prints each API response. It defaults to port `8080`; pass a port as its
first argument to choose another one:

```bash
./test/integration.sh 9090
```

Press Ctrl+C to stop the service and exit the script.
