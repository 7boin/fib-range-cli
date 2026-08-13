# fib-range-cli

`fib-range-cli` prints Fibonacci numbers up to a big integer limit. It also serves a small JSON endpoint for RPC-style checks.

## Quick start

Run the first 100 terms, stopping before values above 50:

```sh
go run . 100 --limit 50
```

Output:

```text
0
1
1
2
3
5
8
13
21
34
```

The count argument is optional and defaults to 10. `--limit` accepts a decimal integer of any size.

## Install

```sh
go install github.com/7boin/fib-range-cli@latest
fib 100 --limit 50
```

## HTTP endpoint

Start the server:

```sh
go run . --serve :8080
```

Request a range:

```sh
curl -s 'http://localhost:8080/fib?n=8&limit=20'
```

```json
{"values":["0","1","1","2","3","5","8","13"],"count":8}
```

`GET /healthz` returns `{"status":"ok"}`. The endpoint is read-only and has no authentication.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `count` | `10` | Maximum number of terms to print |
| `--limit N` | unset | Stop before values greater than N |
| `--serve ADDR` | unset | Serve JSON on the given address |

Exit codes: `0` for success, `1` for server errors, `2` for invalid arguments.

## How it works

The range builder uses `math/big.Int` so large limits do not overflow. It starts at zero and one, appends each value, and stops when the next value would exceed `--limit` or the count is reached. The HTTP handler shares the same builder and returns values as decimal strings.

## Development

```sh
go test ./...
go vet ./...
```

The project uses only the Go standard library and does not enable cgo.

## Limitations

The count is capped at 10,000 terms per request to keep memory bounded. The server has no rate limiting or persistence; put it behind your own gateway if it needs to be public.
