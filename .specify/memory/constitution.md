<!--
Sync Impact Report
- Version change: template → 1.0.0
- Added principles: I. Clean Architecture Layers, II. Test Coverage for Behaviour,
  III. API Contract Stability, IV. Minimal Dependencies & Current Toolchain,
  V. Observability & Safe Failure
- Added sections: Technical Constraints, Development Workflow, Governance
- Templates requiring updates: none (plan/spec/tasks templates read this file at runtime)
- Follow-up TODOs: none
-->

# 01cloud Helm CD Constitution

## Core Principles

### I. Clean Architecture Layers

Code lives in the layer that owns it: `internal/app/domain` (models, interfaces,
factories; no framework or database imports), `internal/app/application`
(use cases and service contracts), `internal/app/adapter` (HTTP controllers,
PostgreSQL/GORM, Helm index fetching). Dependencies point inward only: the domain
never imports adapters. `cmd/app/main.go` only wires dependencies together.

### II. Test Coverage for Behaviour

Every feature or bug fix adds or updates automated tests with `go test ./...`.
Domain and use-case logic gets unit tests that use the repository interfaces,
not a live database. A bug fix includes a test that fails without the fix.
`go vet ./...` and `gofmt` must be clean before merge.

### III. API Contract Stability

The HTTP API (repository CRUD, sync, chart, chart-version and category endpoints)
is a public contract for 01cloud platform consumers. Changes to routes, request or
response JSON fields, or status codes must be backward compatible, or be
documented in the spec and in `CHANGELOG/` as a breaking change. Database schema
changes go through `build/init.sql` (or an explicit migration) and stay compatible
with existing data.

### IV. Minimal Dependencies & Current Toolchain

The project targets the latest stable Go release (currently Go 1.27, pinned in
`go.mod` and the `Dockerfile`). New third-party modules need a reason stated in
the plan; prefer the standard library. Do not add new uses of deprecated APIs
(for example `io/ioutil`). Keep `go.mod` tidy.

### V. Observability & Safe Failure

Errors are wrapped with context (`fmt.Errorf("...: %w", err)`), checked, and never
silently dropped. Logging uses `logrus` with useful fields (repo name, chart,
version). A failing sync of one Helm repository or chart must not corrupt stored
data or stop other repositories from syncing. Secrets (DB credentials, repo auth)
come from environment/config and never appear in logs or code.

## Technical Constraints

- Language/runtime: Go 1.27, `gin` for HTTP, GORM over PostgreSQL, Helm v3 libraries
  for chart parsing.
- Configuration via `.env` / environment variables (`viper`, `godotenv`); keep
  `.env.sample` updated when adding settings.
- Container build is the multi-stage `Dockerfile`; it must build with
  `docker build .` without extra tooling.
- Lint with golangci-lint v2 using `.golangci.yml`; do not add new lint findings.

## Development Workflow

- Use spec-kit for non-trivial features: `/speckit-specify` → `/speckit-plan` →
  `/speckit-tasks` → `/speckit-implement` → `/speckit-converge`. Specs live under
  `specs/` and are committed with the code.
- Branch from `main` using the prefixes the CI workflow watches (`feat/`, `fix/`,
  `refactor/`, `test/`, ...). Commit messages follow Conventional Commits
  (enforced by commitlint).
- Every PR passes `make test`, `go vet ./...`, and the lint workflow, and states
  how it follows this constitution when it touches principles I–V.

## Governance

This constitution takes precedence over other conventions in the repository.
Amendments are made through a PR that updates this file, explains the reason,
and bumps the version: MAJOR for removing or redefining a principle, MINOR for
adding a principle or section, PATCH for wording fixes. Plans produced by
`/speckit-plan` must pass the constitution check; any exception is recorded with
its justification in the plan's Complexity Tracking section.

**Version**: 1.0.0 | **Ratified**: 2026-12-10 | **Last Amended**: 2026-12-10
