# HTTP examples

Start the local endpoint:

```sh
go run . --serve :8080
```

Fetch eight terms with a maximum value of 20:

```sh
curl -s 'http://localhost:8080/fib?n=8&limit=20'
```

Response:

```json
{"values":["0","1","1","2","3","5","8","13"],"count":8}
```

Check readiness:

```sh
curl -s 'http://localhost:8080/healthz'
```

```json
{"status":"ok"}
```

Invalid query values return `400` with a JSON error. Unsupported methods return `405` and set the `Allow` header.
