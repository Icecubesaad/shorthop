# ShortHop

A small in-memory URL shortener using only Go's standard library. Create links with `POST /links` (`{"url":"https://example.com"}`), list them with `GET /links`, inspect click counts with `GET /links/{code}/stats`, delete with `DELETE /links/{code}`, and redirect via `GET /{code}`. `GET /health` reports readiness. URLs must be absolute HTTP(S) URLs without embedded credentials. Data is intentionally ephemeral and resets on restart.

## Run locally

```sh
go test ./...
go run .
PORT=8091 go run .
curl -sS -X POST localhost:8091/links -H 'content-type: application/json' -d '{"url":"https://example.com"}'
```

`PORT` defaults to `8091`. Build with `docker build -t shorthop .`; run with `docker run --rm -p 8091:8091 shorthop`. No external Go modules or secrets are required.
