# go-mysql AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-mysql`: a GORM MySQL wrapper whose `DB` interface makes mocking easy.
- Depends on no other go-*. Consumers: the repository layer of every demo-* — required infrastructure.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `NewDB(ctx, cfg Config) (DB, error)` | Construct and ping; failure returns an error, never Fatal |
| `NewDBWithRetry(ctx, cfg)` | Exponential-backoff retry on the startup connect and ping |
| The `DB` interface (`db_iface.go`) | Exposes the GORM methods that are needed, so a business repository depends on the interface rather than the implementation |
| `dsn.go` / `errors.go` | DSN assembly and error classification |

Convention: share one DB per process and `Close` it on shutdown; every query in the repository layer uses `WithContext(ctx)`.

## Design constraints (doc.go is the source of truth)

- The caller injects `Config`, which carries the connection-pool parameters. No viper, no environment reads, no `log.Fatal`, no package-level singletons.
- `New*` returns the `DB` interface; `mock_test.go` provides a sqlmock/gorm mock.
- Secure defaults: structured configuration defaults to TLS (`required`). A raw `DSN` that crosses machines must carry TLS — loopback and unix sockets are the exception, and anything else needs `AllowUnsafeDSN`. The password and the DSN never reach a log, because `String`, `GoString` and `LogValue` redact them.

## Rules for changing this library

- A breaking change to the public API, above all to the `DB` interface's method set, takes CHANGELOG plus a major version. Adding or removing an interface method affects every demo repository, so grep the callers first.
- A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: construction success and failure, DSN edges, retry, and error classification. An in-memory sqlite database can serve as an integration test.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
