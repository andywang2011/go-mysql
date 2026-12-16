# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.2] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.

## [0.6.1] - 2026-12-15

### Changed

- `github.com/go-sql-driver/mysql` v1.10.1 → v1.11.0; indirect `golang.org/x/text` v0.45.0.
- Tests: a duplicated nil-receiver test (staticcheck SA4000) now covers `Ping`/`Close` on a nil `*mysqlDB`.

## [0.6.0] - 2026-12-14

### Added

- `Config.SkipDefaultTransaction` and `Config.PrepareStmt`, passed to GORM. GORM wraps every create, update and delete in its own transaction (an extra BEGIN and COMMIT round trip); both default to false, which keeps today's behaviour.

### Changed

- `TLSSkipVerify` and `TLSDisabled` in the structured config toward a host that is not this machine now need `AllowUnsafeDSN`, the same opt-in the raw DSN already required for `tls=skip-verify` and for no TLS. Loopback hosts are exempt. **Behaviour change.**
- `NewDBWithRetry` reports the attempts actually made ("after 1 attempt(s)" when a permanent error such as access denied stopped it), not `Retry.MaxAttempts`.
- The unexported `*mysqlDB.Gorm()` duplicate of `GORM()` is removed.
- `Config` documents that `MaxAllowedPacket`, `Location`, `TimeoutSec`, `ReadTimeout` and `WriteTimeout` are DSN parameters and are ignored when `DSN` is set.

### Internal

- The package-level test hooks (`openGorm`, `getSQLDB`, `newDBWithConfig`, `pingSQLDB`) are gone; `NewDB` and `NewDBWithRetry` run on an unexported `opener` that tests replace on their own instance (no shared state, safe for `t.Parallel`).
- `review3_test.go` and `mock_test.go` merged into the test files of the code they cover.

### Security

- A raw `Config.DSN` that leaves the machine now needs TLS: no `tls=` parameter, `tls=false` and `tls=preferred` (which an attacker can downgrade) are refused unless `AllowUnsafeDSN` is set. Loopback hosts and unix sockets are exempt. Before, the structured config defaulted to TLS while a raw DSN silently did not. **Behaviour change.**
- `Config.LogValue` (`slog.LogValuer`): the JSON handler no longer prints `Password` and `DSN`; before, only `fmt` verbs were masked.

### Added

- `Config.ReadTimeout` / `WriteTimeout` (driver `readTimeout` / `writeTimeout`). `TimeoutSec` only bounds dialing, so a half-open connection could hang a query without a context deadline forever.
- `Location` is validated by `Validate`; a typo used to fail at the first connection.

### Fixed

- `Config.SlowThreshold` is honoured by the default logger; it was validated and defaulted to 1s but the logger hard-coded 200ms. **Behaviour change** (default is now 1s).
- `NewDBWithRetry` stops at once for access denied (1045), no access to the database (1044), unknown database (1049) and host not allowed (1130); it used to retry them for the whole back-off.

### Internal

- `config_redact.go` merged into `config.go`.

## [0.5.1] - 2026-12-13

### Added

- Fuzz test for `BuildDSN` (`FuzzBuildDSN`).

## [0.5.0] - 2026-12-12

### Changed

- The concrete connection type `MysqlDB` is now unexported (`mysqlDB`); use the `DB` interface returned by `NewDB` / `NewDBWithRetry`.
- `verify-ca` TLS mode now verifies the chain in `tls.Config.VerifyConnection`, so resumed TLS sessions can no longer bypass the check.

## [0.4.0] - 2026-12-12

### Security

- `Config` implements `String` / `GoString` with `Password` and `DSN` masked, so `%v`, `%+v` and `%#v` no longer leak them.

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Tests renamed from opaque ids (`s121_*`, `p1_`, `review_p2_`) to descriptive names; added `ExampleNewDBWithRetry`.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Security

- The default GORM logger logs statements with `?` placeholders, never parameter values (P2 B9).

### Added

- S-121: `Config.MaxAllowedPacket` (0 keeps the driver default of 64 MiB).

### Security

- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).
- S-121: the structured (non-DSN) connection is now encrypted by default (`tls=true`, certificate and host name
  verified). New `Config.TLSMode`: `required` (default), `verify-ca` (needs `TLSCA`), `skip-verify`, `disabled`
  (cleartext, must be explicit), and `Config.TLSCA`. **Behavior change**: servers without TLS now need
  `TLSMode: disabled`.
- S-121: `Validate` parses a raw `DSN` and rejects `allowAllFiles`, `allowCleartextPasswords` and
  `tls=skip-verify` (and unparseable DSNs) unless `Config.AllowUnsafeDSN` is set (**behavior change**).
- S-121: `BuildDSN` starts from `mysql.NewConfig()`, so the driver defaults stay on: `checkConnLiveness` is no
  longer forced to `false` and `maxAllowedPacket` is the driver default (64 MiB) instead of `0` (**behavior change**).

## [0.2.2] - 2026-11-30

### Breaking

- Built DSN default `loc` changed from `Local` to `UTC` (override with `Config.Location`).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

### Changed

- **Breaking:** exported field `MysqlDB.Gorm` replaced by the `Gorm()` method (`GORM()` kept for the `DB` interface).
- **Breaking:** `NewDB` and `NewDBWithRetry` take a `context.Context` first; retry stops on cancellation.

## [0.1.0] - 2026-11-07

### Added

- GORM-backed DB interface with pool defaults and optional startup retry.
