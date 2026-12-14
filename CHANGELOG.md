# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
