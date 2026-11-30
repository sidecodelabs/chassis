# chassis

A small, opinionated service chassis for Go: errors, logging, HTTP, and Postgres.

> **Status:** pre-v1. The API may change between minor versions until v1.0.0.

## Requirements

Go 1.24 or later.

## Install

```sh
go get github.com/sidecodelabs/chassis@latest
```

## Packages

| Package | Purpose                                          | Status  |
|---------|--------------------------------------------------|---------|
| `ctxx`  | Request-scoped metadata on `context.Context`     | planned |
| `errx`  | Typed errors with HTTP status and wire type      | planned |
| `logx`  | `log/slog` setup with request-aware attributes   | planned |
| `idx`   | Correlation IDs, entity IDs, and secure tokens   | planned |
| `confx` | Typed configuration loading                      | planned |
| `dbx`   | Postgres pool, error translation, transactions   | planned |
| `httpx` | Middleware, response envelope, internal client   | planned |
| `reqx`  | Request parsing and validation helpers           | planned |

## Design principles

- **Standard library first.** Third-party dependencies only where they clearly earn their place.
- **Errors are values.** Creating an error has no side effects; errors are logged once, at the boundary.
- **Real HTTP status codes.** No `200 OK` with `"status": false`.
- **Context carries request metadata.** No hidden global state beyond the default `slog` logger.
- **Small surface, fully documented, fully tested.**

## License

MIT — see [LICENSE](LICENSE).
