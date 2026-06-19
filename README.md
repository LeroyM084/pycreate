# pycreate

[![CI](https://github.com/LeroyM084/pycreate/actions/workflows/ci.yml/badge.svg)](https://github.com/LeroyM084/pycreate/actions/workflows/ci.yml)
[![CodeQL](https://github.com/LeroyM084/pycreate/actions/workflows/codeql.yml/badge.svg)](https://github.com/LeroyM084/pycreate/actions/workflows/codeql.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/LeroyM084/pycreate)](https://goreportcard.com/report/github.com/LeroyM084/pycreate)
[![License](https://img.shields.io/github/license/LeroyM084/pycreate.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/LeroyM084/pycreate?include_prereleases&sort=semver)](https://github.com/LeroyM084/pycreate/releases)

Go CLI to bootstrap ready-to-code Python projects: pick a framework,
dependency packs, install via [`uv`](https://github.com/astral-sh/uv), get a
clean project skeleton with optional Git, quality tooling and Docker.

---

## Table of contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
- [Supported frameworks and packs](#supported-frameworks-and-packs)
- [Development](#development)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Features

- Interactive TUI (Charm/`huh`) guiding the user through every choice.
- Non-interactive mode through flags for scripting.
- Curated dependency packs (`data`, `ia`, `web`) and individual extras.
- Quality toolchain (`ruff`, `black`, `pre-commit`) ready to run.
- Optional `Dockerfile` + `docker-compose.yml` generation.
- Git init + initial commit.
- Single self-contained binary (all templates embedded).

## Requirements

- [Go](https://go.dev) (build-time only — version pinned in `go.mod`).
- [uv](https://github.com/astral-sh/uv) at runtime to install dependencies.
- `git` at runtime when using `--git`.

## Installation

### From source

```bash
make build           # produces ./pycreate
# or
make install         # installs into $GOBIN
```

### From a release

Download the archive matching your platform from the
[releases page](https://github.com/LeroyM084/pycreate/releases), verify the
checksum and place `pycreate` in your `PATH`.

## Usage

### Interactive mode

```bash
pycreate new
```

### Non-interactive mode

```bash
pycreate new myapp \
  --framework flask \
  --pack data \
  --git --quality --docker \
  --no-interactive
```

### List available frameworks and packs

```bash
pycreate list
pycreate list --json   # machine-readable
```

### Print version

```bash
pycreate version
```

### Shell completion

```bash
pycreate completion bash   # or zsh / fish / powershell
```

### Dry run

```bash
pycreate new myapp --framework flask --no-interactive --dry-run
```

## Supported frameworks and packs

| Framework | Description                |
|-----------|----------------------------|
| `flask`   | Flask web microframework   |
| `fastapi` | FastAPI async API          |
| `none`    | Plain Python script        |

| Pack   | Contents                              |
|--------|---------------------------------------|
| `data` | pandas, numpy, streamlit              |
| `ia`   | torch, scikit-learn, numpy            |
| `web`  | requests, httpx, beautifulsoup4       |

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and
[CLAUDE.md](CLAUDE.md) for the architectural conventions.

Common commands:

```bash
make build        # build the binary
make test         # run tests
make test-race    # run tests with the race detector
make cover        # produce a coverage report
make lint         # run golangci-lint
make vuln         # run govulncheck
make fmt          # format the codebase
```

## Contributing

Pull requests are welcome — please read
[CONTRIBUTING.md](CONTRIBUTING.md) first.

## Security

Vulnerabilities should be reported privately. See [SECURITY.md](SECURITY.md).

## License

Distributed under the [MIT License](LICENSE).
