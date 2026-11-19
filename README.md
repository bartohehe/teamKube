# teamKube

A self-hosted panel for a home Kubernetes cluster, styled as a JRPG party
screen. Applications are characters with HP bars, their pods are the squad,
and each node is a camp. The first screen answers one question in a few
seconds: is everything working, and if not, what and where.

The interface is in Polish. Single user, open source.

> **Status:** milestone 6, all planned milestones done. The party screen lists every application with
> HP, status effects, level and address, and updates live. Each character
> card shows CPU and memory (with metrics-server), the squad of pods,
> equipment and a live pod log, and has three commands: Wskrześ (delete a
> pod so its controller recreates it), Odnów siły (`kubectl rollout
> restart`) and Odpraw z drużyny (delete the app's workloads after typing
> the namespace; volumes and secrets stay). The panel needs a password, and
> it ships as a container image with Kubernetes manifests. The camp (nodes,
> disk, Zaplecze), the map (addresses, certificates, Odnów ochronę) and the
> log (events, rollouts, panel actions) are in place, and below 600 px the panel switches to a phone layout
> with a bottom bar.

## Requirements

- Go 1.26 or newer
- Node.js 22.12+ (or 20.19+) with npm
- [Task](https://taskfile.dev): `winget install Task.Task` on Windows,
  `brew install go-task` on macOS
- [golangci-lint](https://golangci-lint.run) v2 for `task lint`:
  `winget install GolangCI.golangci-lint` or `brew install golangci-lint`

## Password

The panel never runs without a login. There is one account with one
password, given to the panel as an argon2id hash in
`TEAMKUBE_PASSWORD_HASH`. Create the hash (at least 12 characters, asked
twice, not shown):

```powershell
task hash-password
```

or, with the container image:

```powershell
docker run --rm -it ghcr.io/bartohehe/teamkube hash-password
```

Sessions live in the panel's memory: they last up to 7 days and end after
24 hours without use, or when the panel restarts. After 5 wrong passwords
within 15 minutes, logins from that address wait. Behind an ingress
controller all clients share that address, which is intended: nobody can
dodge the limit by switching addresses.

## Connecting to the cluster

Outside the cluster the panel reads the kubeconfig the same way kubectl
does: the `KUBECONFIG` variable, or `~/.kube/config`, with its current
context. For a Talos cluster:

```powershell
talosctl kubeconfig            # merges the cluster into ~/.kube/config
kubectl get nodes              # check that the context works
```

Optional APIs are detected at start-up: metrics-server (`metrics.k8s.io`),
Gateway API (`HTTPRoute`) and cert-manager. Restart the panel after
installing one.

## Running locally (PowerShell)

Put the hash into `.env` (git-ignored; Task loads it). Keep the single
quotes, the hash contains `$` signs:

```powershell
Copy-Item .env.example .env
# edit .env: TEAMKUBE_PASSWORD_HASH='$argon2id$v=19$...'
```

Development, with hot reload. Go listens on `:8080`, Vite on `:5173` and
forwards `/api` to Go:

```powershell
task dev
# open http://localhost:5173
```

Single binary with the frontend embedded:

```powershell
task run
# open http://localhost:8080
```

Lint and tests, the same as CI:

```powershell
task check
```

The same commands work on macOS and Linux.

## Deploying to the cluster

Images are published to `ghcr.io/bartohehe/teamkube` for every version tag
(`git tag v0.6.0; git push --tags`), for amd64 and arm64. Manifests are in
`deploy/` (Kustomize).

GitHub creates the package as **private**, so the cluster cannot pull it
until you either make it public (GitHub → your profile → Packages →
teamkube → Package settings → Change visibility) or give the Deployment an
`imagePullSecret` with a token that has `read:packages`.

| File | What |
| --- | --- |
| `namespace.yaml` | Namespace `teamkube`, Pod Security `restricted` enforced |
| `serviceaccount.yaml`, `rbac.yaml` | ServiceAccount and a ClusterRole with only what the panel uses |
| `deployment.yaml` | One replica, non-root, read-only root filesystem, no capabilities, seccomp `RuntimeDefault`, probes on `/healthz` and `/readyz` |
| `service.yaml` | ClusterIP on port 80 |
| `ingress.yaml` | Example, not applied by default (see below) |

```powershell
kubectl create namespace teamkube
kubectl -n teamkube create secret generic teamkube-auth --from-literal=password-hash='$argon2id$v=19$...'
kubectl apply -k deploy
kubectl -n teamkube rollout status deployment/teamkube
```

Pin a version instead of `latest` in `deploy/kustomization.yaml`
(`newTag: 0.6.0`; git tag `v0.6.0` publishes image tag `0.6.0`). To try it before setting up access:

```powershell
kubectl -n teamkube port-forward svc/teamkube 8080:80
# open http://localhost:8080
```

### What the panel may do (RBAC)

Read: namespaces, nodes, pods, services, PVCs, workloads and their
ReplicaSets/ControllerRevisions, CronJobs, Ingresses, events, and when
installed HTTPRoutes, Gateways, cert-manager Certificates and metrics.
Also `pods/log` and `nodes/proxy` (disk usage). Write: delete pods; patch
and delete Deployments, StatefulSets and DaemonSets; delete CronJobs; patch
`certificates/status`. **No access to Secrets or ConfigMaps at all.**

## Access from outside: VPN, not the internet

The panel can restart and delete applications and read their logs. Do not
expose it to the internet, not even behind its login. To reach it from
outside home, connect to your home network through a VPN and use the
panel's internal address:

- **WireGuard**: a WireGuard server at home (on the router, or as a pod
  with a UDP port forwarded on the router). The phone or laptop joins the
  home network and opens the internal address.
- **Tailscale**: a Tailscale node at home (subnet router for the home
  network, or the Tailscale Kubernetes operator). No port forwarding;
  access is limited to your tailnet.

In both cases the internal DNS name (`*.home.arpa`) must resolve over the
VPN, e.g. by pointing the VPN clients at AdGuard Home.

### TLS

The panel itself speaks plain HTTP. Its session cookie is `Secure`, so
browsers send it only over HTTPS (or to `localhost`). Terminate TLS in
front of it, for example:

- **Ingress + cert-manager** with a home CA: fill in `deploy/ingress.yaml`
  (host, `ingressClassName`, the cert-manager issuer annotation and `tls`),
  add it to `kustomization.yaml`, and trust the CA on your devices.
- **Tailscale Serve**: `tailscale serve` on the Tailscale node gives the
  panel an HTTPS name with a valid certificate inside the tailnet.

The panel also sends `Content-Security-Policy`, `X-Frame-Options: DENY` and
rejects state-changing requests from other origins.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `TEAMKUBE_PASSWORD_HASH` | (required) | argon2id hash of the password |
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
cmd/teamkube/   entry point and the hash-password command
internal/       Go packages: config, auth, cluster, party rules, live updates,
                actions, audit, HTTP server
web/            React + TypeScript + Vite frontend, embedded with go:embed
deploy/         Kustomize manifests
```

## License

To be decided.
