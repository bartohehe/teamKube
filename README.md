# teamKube

A self-hosted panel for a home Kubernetes cluster, styled as a JRPG party
screen. Applications are characters with HP bars, their pods are the squad,
and each node is a camp. The first screen answers one question in a few
seconds: is everything working, and if not, what and where.

The interface is in Polish. Single user, open source.

> **Status:** milestone 3. The party screen lists every application with
> HP, status effects, level and address, and updates live. Each character
> card shows CPU and memory (with metrics-server), the squad of pods,
> equipment and a live pod log, and has three commands: Wskrześ (delete a
> pod so its controller recreates it), Odnów siły (`kubectl rollout
> restart`) and Odpraw z drużyny (delete the app's workloads after typing
> the namespace; volumes and secrets stay). The camp, map and log screens
> are still empty.
>
> **There is no login yet** (milestone 4). Until then run the panel only on
> your own machine. It rejects cross-site requests, but anyone who can reach
> its port can restart and delete applications.

## Requirements

- Go 1.26 or newer
- Node.js 22.12+ (or 20.19+) with npm
- [Task](https://taskfile.dev): `winget install Task.Task` on Windows,
  `brew install go-task` on macOS
- [golangci-lint](https://golangci-lint.run) v2 for `task lint`:
  `winget install GolangCI.golangci-lint` or `brew install golangci-lint`

## Connecting to the cluster

Outside the cluster the panel reads the kubeconfig the same way kubectl
does: the `KUBECONFIG` variable, or `~/.kube/config`, with its current
context. For a Talos cluster:

```powershell
talosctl kubeconfig            # merges the cluster into ~/.kube/config
kubectl get nodes              # check that the context works
```

The panel only reads from the cluster in this version. Optional APIs are
detected at start-up: metrics-server (`metrics.k8s.io`), Gateway API
(`HTTPRoute`) and cert-manager. Restart the panel after installing one.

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
| `TEAMKUBE_TROUBLE_AFTER` | `3m` | How long a pod may keep starting before it counts as trouble |
| `KUBECONFIG` | `~/.kube/config` | Kubeconfig used outside the cluster |

## Grouping and annotations

Pods and workloads become characters by the label
`app.kubernetes.io/part-of`, then `app.kubernetes.io/instance`, and
otherwise by namespace. `kube-system`, `kube-public` and `kube-node-lease`
are not characters. Two optional annotations, on a workload (or on the
namespace when the namespace is the character), change what is shown:

| Annotation | Example | Effect |
| --- | --- | --- |
| `druzyna/display-name` | `Portal kursów` | Character name |
| `druzyna/color` | `#FFC25C` | One of the eight portrait colors |

## Layout

```
cmd/teamkube/   entry point
internal/       Go packages (config, HTTP server, later: cluster, rules, actions)
web/            React + TypeScript + Vite frontend, embedded with go:embed
```

## License

To be decided.
