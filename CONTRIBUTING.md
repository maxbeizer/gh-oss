# Contributing to gh-oss

Thanks for your interest in contributing! Here's how you can help.

## Reporting bugs

Open a [GitHub issue](https://github.com/maxbeizer/gh-oss/issues/new) with:

- Steps to reproduce
- Expected vs actual behavior
- Go version and OS

## Suggesting features

Open an issue describing the use case and how you'd like it to work.

## Development setup

**Prerequisites:** Go 1.22+ and the [GitHub CLI](https://cli.github.com/).

```bash
git clone https://github.com/maxbeizer/gh-oss.git
cd gh-oss
make build
make test
```

Useful make targets:

| Command | Description |
|---|---|
| `make build` | Build the binary |
| `make test` | Run unit tests |
| `make test-race` | Run tests with race detector + coverage |
| `make ci` | Full CI check (build + vet + test-race) |
| `make lint` | Run golangci-lint (if installed) |
| `make fmt` | Format code |
| `make install-local` | Install extension from local checkout |

## Submitting a pull request

1. Fork the repo and create a branch from `main`.
2. Run `make ci` and ensure it passes.
3. Run `make fmt` to format your code.
4. Write or update tests for your changes.
5. Open a pull request with a clear description of what you changed and why.

## Code style

- Follow idiomatic Go conventions.
- Keep functions focused and small.
- Use table-driven tests.
- Document exported functions and types.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
