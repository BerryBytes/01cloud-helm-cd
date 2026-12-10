# 01cloud Helm CD

[![Go Version](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go)](./go.mod)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)

`01cloud-helm-cd` is a Go service for managing Helm repositories and syncing chart metadata into PostgreSQL.

It provides APIs to:

- create, update, list, and delete Helm repositories
- trigger repository sync and ingest chart metadata
- browse charts, chart versions, and categories

## Why This Project

Running Helm repositories at scale needs more than simple index fetches. This service helps teams centralize chart metadata and expose it through internal APIs for platform workflows.

## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Run and Develop](#run-and-develop)
- [API Overview](#api-overview)
- [Roadmap](#roadmap)
- [Spec-Driven Development](#spec-driven-development)
- [Contributing](#contributing)
- [Security](#security)
- [Code of Conduct](#code-of-conduct)
- [License](#license)

## Features

- Helm repository CRUD APIs
- On-demand sync of chart index data
- Chart and chart version query endpoints
- PostgreSQL persistence via GORM
- Simple local workflow with `make` targets

## Tech Stack

- Go (`gin-gonic/gin`, `gorm`)
- PostgreSQL
- Helm parsing (`k8s.io/helm`, `helm.sh/helm/v3`)
- Docker (for containerized lint/test/build workflows)

## Project Structure

```text
.
|-- cmd/app/main.go                  # application entrypoint
|-- internal/app/adapter             # router, controllers, persistence adapters
|-- internal/app/application         # use-cases and service contracts
|-- internal/app/domain              # domain models, interfaces, factories
|-- build/init.sql                   # postgres bootstrap script
|-- Dockerfile
`-- Makefile
```

## Quick Start

### 1. Prerequisites

- Go 1.27 or newer
- PostgreSQL 12 or newer
- Docker (optional)

### 2. Setup environment

```bash
cp .env.sample .env
```

### 3. Run the service

```bash
make run-dev
```

Server starts on `http://localhost:8080`.

### 4. Health check

```bash
curl -s http://localhost:8080/
```

Expected response:

```json
{"Hello":"01cloud"}
```

## Configuration

Environment variables (`.env`):

| Variable | Required | Description |
| --- | --- | --- |
| `DB_HOST` | Yes | PostgreSQL host |
| `DB_DRIVER` | Yes | Database driver (typically `postgres`) |
| `DB_USER` | Yes | Database username |
| `DB_PASSWORD` | Yes | Database password |
| `DB_NAME` | Yes | Database name |
| `DB_PORT` | Yes | Database port |
| `API_URL` | No | Base URL for audit log integration |
| `API_SECRET` | No | Token/secret used for audit log requests |

## Run and Develop

```bash
# local run
make run-dev

# quality checks
make fmtcheck
make lint
make unit-test
make qa

# format code
make format
```

## API Overview

Base URL: `http://localhost:8080`

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `GET` | `/` | service hello endpoint |
| `GET` | `/helm/repos` | list repositories |
| `POST` | `/helm/repos` | create repository |
| `PUT` | `/helm/repos/:id` | update repository |
| `DELETE` | `/helm/repos/:id` | delete repository |
| `GET` | `/helm/repos/:id/sync` | trigger repository sync |
| `GET` | `/helm/charts` | list charts |
| `GET` | `/helm/chart/categories` | list chart categories |
| `GET` | `/helm/chart/:id` | get chart details |
| `GET` | `/helm/chart-version/:id` | get chart version details |

Common headers:

- `x-org-id` required by most business endpoints
- `x-user-id` required for create/update/delete repository calls
- `X-API-VERSION` optional, use `v2` for wrapped API response

## Roadmap

- Modernize Go/toolchain and dependencies
- Add OpenAPI/Swagger docs
- Improve end-to-end test coverage
- Add public CI status checks for community PRs

## Spec-Driven Development

This repository uses [GitHub Spec Kit](https://github.com/github/spec-kit) for non-trivial features.
Project rules live in [`.specify/memory/constitution.md`](./.specify/memory/constitution.md), and the
Claude Code skills live in `.claude/skills/`.

```bash
uv tool install specify-cli      # one-time CLI install
specify check                    # verify tooling
```

Then, inside Claude Code at the repository root:

1. `/speckit-specify <what and why>`: writes `specs/NNN-feature/spec.md`
2. `/speckit-clarify` (optional): resolves open questions
3. `/speckit-plan <tech choices>`: writes `plan.md`, checked against the constitution
4. `/speckit-tasks`: writes `tasks.md`
5. `/speckit-implement`, then `/speckit-converge`

Commit `specs/` together with the code.

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](./CONTRIBUTING.md) for setup, coding, and PR guidance.

## Security

See [SECURITY.md](./SECURITY.md) for vulnerability reporting instructions.

## Code of Conduct

This project follows [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).

## License

This project is licensed under Apache License 2.0. See [LICENSE](./LICENSE).
