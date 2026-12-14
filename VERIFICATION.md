# Verification

- `go test ./...` — exercises create/list/redirect/click stats/delete, URL validation, and health.
- `docker build -t shorthop .` — runs tests in the builder and emits a static binary in a scratch runtime image.
- Container smoke: create a link, follow its redirect without automatic redirect following, assert `Location`, then confirm stats increment and delete.

The service binds to `PORT` (default `8091`). Storage is process-local and resets on restart.
