# Contributing

Thanks for your interest in improving `01cloud-helm-cd`.

## Ground Rules

- Be respectful and collaborative.
- Keep pull requests focused and small when possible.
- Add or update tests for behavior changes.
- Run local checks before opening a PR.

## Development Setup

1. Fork and clone the repository.
2. Create your branch from `develop` (or from the branch strategy used by maintainers).
3. Copy environment config:

```bash
cp .env.sample .env
```

4. Ensure PostgreSQL is available and matches your `.env`.
5. Run the service:

```bash
make run-dev
```

## Local Quality Checks

Use the same commands used by maintainers:

```bash
make fmtcheck
make lint
make unit-test
make qa
```

If you need to auto-format:

```bash
make format
```

## Pull Request Process

1. Open a pull request with a clear description of the problem and solution.
2. Include testing notes (what you ran, what changed).
3. Link related issue(s), if any.
4. Wait for maintainer review and address feedback.

## Commit Messages

This repository includes commit linting configuration. Prefer conventional-style commit messages, for example:

- `feat: add repo validation for auth type`
- `fix: handle missing x-org-id header`
- `docs: update local setup instructions`

## Reporting Bugs

Please use GitHub Issues and include:

- expected behavior
- actual behavior
- reproduction steps
- relevant logs/environment info
