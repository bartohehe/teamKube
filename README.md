# teamKube

A self-hosted panel for a home Kubernetes cluster, styled as a JRPG party
screen. Applications are characters with HP bars, their pods are the squad,
and each node is a camp. The first screen answers one question in a few
seconds: is everything working, and if not, what and where.

The interface is in Polish. Single user, open source.

> **Status:** milestone 0, the skeleton. The fixed frame (main menu,
> "W drodze" panel, message window, empty screens) is in place; cluster data
> arrives in milestone 1.

## Requirements

- Go 1.25 or newer
- Node.js 22.12+ (or 20.19+) with npm
- [Task](https://taskfile.dev): `winget install Task.Task` on Windows,
  `brew install go-task` on macOS
- [golangci-lint](https://golangci-lint.run) v2 for `task lint`:
  `winget install GolangCI.golangci-lint` or `brew install golangci-lint`

## Running (PowerShell)

Development, with hot reload. Go listens on `:8080`, Vite on `:5173` and
forwards `/api` to Go:

```powershell
task dev
# open http://localhost:5173
```

Single binary with the frontend embedded:

```powershell
task build
.\bin\teamkube.exe
# open http://localhost:8080
```

Lint and tests, the same as CI:

```powershell
task check
```

The same commands work on macOS and Linux (`./bin/teamkube` there).

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `TEAMKUBE_ADDR` | `:8080` | HTTP listen address |
| `TEAMKUBE_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |

## Layout

```
cmd/teamkube/   entry point
internal/       Go packages (config, HTTP server, later: cluster, rules, actions)
web/            React + TypeScript + Vite frontend, embedded with go:embed
```

## License

To be decided.
