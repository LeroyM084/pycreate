# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `pycreate version` command exposing build version, commit and date,
  populated via `-ldflags`.
- `pycreate list --json` for machine-readable catalog output.
- Global `--verbose` / `--quiet` flags wired into a `slog` text handler.
- `internal/project.ValidateName` to reject path traversal and unsafe project names.
- Cancellation support: subprocess execution honors `context.Context`,
  Ctrl-C cleanly aborts the run.
- Pre-commit configuration for the project itself (`.pre-commit-config.yaml`).
- `.golangci.yml` and updated `Makefile` targets (`cover`, `test-race`,
  `vuln`, `bench`, `release-snapshot`).
- GitHub Actions workflows: CI (lint, test, race, coverage, govulncheck),
  CodeQL, release via GoReleaser.
- Dependabot configuration for `gomod` and `github-actions`.
- Issue and pull request templates, CODEOWNERS.
- `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `CHANGELOG.md`.

### Changed

- Go module path corrected from `github.com/LeroyM084/pycreate.git` to
  `github.com/LeroyM084/pycreate`.
- `internal/runner.Runner` takes a `context.Context` and an `io.Writer` for
  dry-run output, returning a typed `ErrBinaryNotFound`.
- `--quality` now generates `[tool.ruff]` and `[tool.black]` sections in
  `pyproject.toml` and installs the pre-commit git hook automatically when
  combined with `--git`.
- `uv init` step removed; `pycreate` now ships its own `pyproject.toml`
  template.
- All user-facing messages standardized to English.

### Fixed

- The previous `RunE` closure has been extracted into a testable `runNew`
  function; partial generations are rolled back on failure.

## [0.1.0] - YYYY-MM-DD

Initial release.
