# teamKube

Self-hosted panel for a home Kubernetes cluster, designed as a JRPG party
screen. Applications are characters with an HP bar, their pods are the squad
(oddział), a node is the camp (obóz). The first screen must answer within
seconds: "is everything working, and if not, what and where". Open source,
single user.

The owner is learning Go: write idiomatic Go and briefly explain non-obvious
decisions (in comments and in chat).

## Local-only material (never commit)

`PROMPT.md` and `docs/` are git-ignored on purpose. Read them when present:

- `PROMPT.md`: the full brief this file summarises.
- `docs/design/DESIGN.md`: **binding** visual spec (layout, colours,
  typography, components, game vocabulary, status effects, messages, a11y).
- `docs/design/prototype/DruzynaPanel.dc.html` (desktop, all screens) and
  `DruzynaTelefon.dc.html` (phone): behaviour and text spec, not code to copy.
  Data in them is invented. If the prototype and DESIGN.md differ, DESIGN.md
  wins.
- `docs/IDEAS.md`: ideas outside the agreed scope go here, not into code.

## Cluster

- One node now (Lenovo ThinkCentre M920q, Talos Linux, vanilla Kubernetes,
  API `api.k8s.home.arpa`, kubeconfig from `talosctl kubeconfig`). The UI must
  work for 1 to about 6 nodes.
- Apps: MyMind, LogiQ, GameLogg, a course portal, AdGuard Home.
- Talos does not install metrics-server by default. Missing
  `metrics.k8s.io` must degrade to "brak danych" with a one-sentence hint.

## Hard rules

- **Never run a write action against the owner's cluster** (delete pod,
  rollout restart, delete workloads, patch) without explicit consent in chat.
  Test actions with the client-go fake clientset or a local kind cluster.
- No features beyond the brief. No DNS management.
- Before adding a new component or a new game word, propose it in the spirit
  of DESIGN.md and ask.
- Colours, fonts, sizes and spacing come only from `web/src/styles/tokens.css`.
  Zero raw hex values (or other raw design values) in components.
- The panel never reads Secrets and has no RBAC access to them. Secret counts
  are derived from pod specs.
- Every action is a POST, is audit-logged, and reports its result (also
  errors) through the message window only. No toasts.
- After each milestone: stop, show how to run it in PowerShell, what works,
  what is left, and commit. Never commit `PROMPT.md` or `docs/`.

## Stack

- **Backend:** Go (module `github.com/bartohehe/teamkube`, go 1.26+, which
  client-go v0.37 requires),
  `client-go` with `SharedInformerFactory` as the state cache, `net/http`
  with Go 1.22 routing patterns, Server-Sent Events for live updates,
  `log/slog` for logs. Out of cluster via `KUBECONFIG`, in cluster via
  in-cluster config and a ServiceAccount.
- **Frontend:** React 18, TypeScript, Vite, TanStack Query. No UI libraries,
  no Tailwind. Fonts are local (`@fontsource/pixelify-sans`,
  `@fontsource/rubik`). Built into the binary with `go:embed`.
- **Commands:** `Taskfile.yml` (go-task). Everything must work from
  PowerShell; do not assume make or bash.
- **Language:** code, identifiers and comments in English. UI text in Polish.

## Repository layout

```
cmd/teamkube/        main: config, wiring, HTTP server, graceful shutdown
internal/config/     env configuration (TEAMKUBE_*), pure FromEnv(getenv)
internal/party/      pure domain rules: grouping, HP, effects, level,
                     promotion, initials, addresses; Build(Input) Snapshot
internal/cluster/    kubeconfig / in-cluster config, API discovery,
                     informers and listers, conversion to party.Input
internal/live/       Hub (current snapshot + SSE subscribers), debounced Run
internal/actions/    Wskrześ, Odnów siły, Odpraw: cache check, API call, audit
internal/audit/      audit ring (200 newest) + structured log lines
internal/auth/       argon2id password, in-memory sessions, login limiter
internal/server/     routes, handlers (session, login, snapshot, stream, logs,
                     actions, health), session guard, write guard,
                     security headers, static UI
cmd/teamkube/hashpassword.go  `teamkube hash-password` subcommand
deploy/              Kustomize: namespace, SA, RBAC, Deployment, Service,
                     example Ingress
Dockerfile           node build -> go build -> distroless static:nonroot
web/                 Vite + React app (own package.json)
web/src/api/         snapshot types (mirror party/types.go), live hook,
                     pod log stream hook
web/embed.go         package web: //go:embed all:dist (must sit next to dist/)
web/dist/.gitkeep    keeps dist/ in git so Go compiles before a frontend build;
                     a Vite plugin re-creates it after each build
web/src/styles/      tokens.css (all design tokens), base, components, layout
web/src/text/        pl.ts (all UI strings), format.ts (plurals, relative time)
web/src/lib/         small pure helpers (portrait colour)
web/src/app/         routing (hash based), action state (reducer + hook),
                     idle messages
web/src/test/        fixtures for tests
web/src/components/  shared UI pieces
web/src/screens/     one file per screen
```

**npm lock file on Windows:** `npm install <pkg>` on Windows drops the
optional `@emnapi/*` entries Linux needs, and `npm ci` then fails in CI.
After adding or removing a package, regenerate the lock file from scratch
(`rm -r node_modules, package-lock.json; npm install` in `web/`) and check
that `node_modules/@emnapi/core` is in `package-lock.json`.

`go.mod` has `ignore ./web/node_modules` (since Go 1.25): some npm packages ship
`.go` files that would otherwise break `go test ./...` and golangci-lint.

## Architecture decisions

- **Domain rules are pure functions with table-driven tests**: grouping pods
  into characters (`app.kubernetes.io/part-of`, then `instance`, then
  namespace), HP, level, last promotion, status effects, event translation.
  `internal/cluster` only feeds them data from listers.
- **The backend sends structured data, the frontend owns the wording.**
  Events are translated in Go into typed entries (kind plus parameters, e.g.
  "promoted, app, version"); Polish sentences are built in `web/src/text`.
  Action errors are codes plus parameters, phrased by the frontend. This keeps
  every Polish string in one module.
- **Portrait colour:** the backend sends a palette index only when the
  `druzyna/color` annotation names one of the eight portrait colours. The
  frontend derives the colour from the name otherwise (`lib/portrait.ts`).
- **Plurals and time** go through `Intl.PluralRules`,
  `Intl.RelativeTimeFormat` and `Intl.NumberFormat` in `text/format.ts`.
- **Routing:** hash based (`#/party`, `#/camp`, ...), no router library and
  no server-side fallback needed.
- **Message window:** shows the latest action of the current navigation
  (`currentRecord`, blinking ▼) or else the idle message for the screen.
  Navigation started by the panel itself (after Odpraw) uses
  `go(href, { keepMessage: true })` so the result stays.
- **Actions (backend):** `POST /api/pods/{ns}/{pod}/revive`
  `{allowOrphan}`, `POST /api/apps/{ns}/{key}/restart`,
  `POST /api/apps/{ns}/{key}/dismiss` `{confirm}`. Targets come from the
  informer cache (same grouping as the snapshot). Revive deletes with a UID
  precondition and refuses ownerless pods unless `allowOrphan`. Restart is
  the `kubectl rollout restart` strategic merge patch of
  `kubectl.kubernetes.io/restartedAt` on Deployments, StatefulSets and
  DaemonSets. Dismiss checks `confirm == namespace` again and deletes
  Deployments, StatefulSets, DaemonSets and CronJobs (Background
  propagation); PVCs, Secrets, ConfigMaps and the namespace stay. Errors are
  `{error: code, changed: [...]}`. Every call, failed or not, is audited.
- **Login:** one password; `TEAMKUBE_PASSWORD_HASH` (argon2id PHC string,
  required, validated at start-up) comes from Secret `teamkube-auth`.
  Sessions: 32 random bytes in cookie `teamkube_session` (HttpOnly, Secure,
  SameSite=Strict), stored in memory by SHA-256, 24 h idle / 7 days max,
  lost on restart. 5 failures per address per 15 min, then 429 with
  Retry-After; one argon2 check at a time (64 MiB each). Open without a
  session: `/healthz`, `/readyz`, `GET /api/session`, `POST /api/login`,
  `POST /api/logout`, static files. The frontend (`Root.tsx`) mounts the
  panel only with a session; any 401 fires `teamkube:unauthorized` and
  shows the login screen ("Sesja wygasła").
- **TLS:** the panel speaks plain HTTP; TLS is terminated in front of it
  (Ingress + cert-manager, or Tailscale Serve). Secure cookies still work
  on `http://localhost` for development. Never exposed to the internet:
  access from outside goes through a VPN (README).
- **Security headers:** CSP (self only, inline styles allowed for bar
  widths), `frame-ancestors 'none'` / `X-Frame-Options: DENY` against
  clickjacking, nosniff, no referrer.
- **Write guard (CSRF):** every POST needs `Content-Type: application/json`
  and, when the browser sends `Origin`, its host must equal the request
  Host. Added in milestone 3 because actions exist from then on.
- **Actions (frontend):** `app/actions.ts` is a pure reducer of action
  records. A record lists the pods it replaces (`podKey` = name@createdAt,
  since StatefulSet pods reuse names) and finishes only when the snapshot
  shows them gone and a replacement ready (revive) or all pods ready
  (restart). Replaced pods show "Wstaje: restart z panelu". Ownerless pods
  get a warning dialog first; Odpraw needs the namespace typed.
- **Health:** `/healthz` never touches the cluster; `/readyz` turns ready
  only after the informer caches have synced.
- **Live data:** informer events signal `Cluster.Changes()`; `live.Run`
  debounces them (300 ms), rebuilds the whole snapshot from listers, and
  also rebuilds every 15 s for time-based state (the trouble threshold).
  Identical JSON is not re-sent. `/api/stream` sends the full snapshot as
  `event: snapshot`; the frontend writes it into the TanStack Query cache.
- **Optional APIs** (Gateway API, cert-manager, metrics.k8s.io) are
  discovered once at start-up; HTTPRoutes and Gateways are read through the
  dynamic client so there is no Gateway API Go dependency.
- **Grouping details:** workloads use their own labels, then pod template
  labels. Routes belong to the characters whose pods their backend Services
  select, falling back to the route's labels. `druzyna/display-name` and
  `druzyna/color` are read from the main workload, other workloads, then the
  namespace (only when the namespace is the character).
- **Effects details:** failures beat pending states; CrashLoopBackOff after
  OOMKilled shows "Wyczerpany"; unknown waiting reasons count as "Wstaje";
  Failed pods (e.g. Evicted) are "Nieprzytomny" and do not count in HP;
  "Odpoczywa" shows on the list only when nothing in the squad runs.
- **Main workload** (level): the one named like the group key, else the
  first Deployment alphabetically, then StatefulSet, DaemonSet, CronJob.
  Main container: `kubectl.kubernetes.io/default-container`, else the first.
- **Metrics:** metrics.k8s.io has no watch, so `Cluster` polls PodMetrics
  every 15 s and signals a change when usage differs. On a failed poll the
  usage is cleared ("brak danych") rather than left stale. CPU and memory of
  a character are summed over running pods against limits, else requests
  (only when every container has one), else shown without a bar.
- **Equipment:** images from workload templates and pods; PVCs mounted by
  pod specs plus StatefulSet claims `<template>-<sts>-<n>`; the secret count
  comes from envFrom, secretKeyRef and (projected) volumes in the specs.
- **Pod log:** `GET /api/pods/{ns}/{pod}/logs?container=&previous=true` is
  SSE with events `start`, `line` (`{time,text}`), `end` and `failure`
  (`{error: code}`; not `error`, which EventSource uses itself). Tail 500,
  follow unless previous. The pod must exist in the informer cache. For a
  container whose previous run failed, the card shows that run's log too.
  The frontend batches lines every 50 ms (setTimeout, so it also works in a
  background tab) and keeps the last 1000.
- **Camp (Obóz):** `party.NodeViews`: Ready condition and its transition
  time, model from `druzyna/model` else `nodeInfo.osImage`, CPU/memory from
  NodeMetrics against allocatable (polled with pod metrics), disk from the
  kubelet `stats/summary` through the API server proxy every 60 s (needs
  `nodes/proxy` get), pod slots = active pods on the node / allocatable pods.
  One node shows "Wolne miejsce w obozie".
- **Map (Mapa):** one place per host from Ingress and HTTPRoute; owner is
  the first character found for the route. Certificates (cert-manager,
  dynamic informer) match by the Ingress TLS secret name first, then by DNS
  name (one-label wildcards). `party.CertState`: valid, expiring (14 days or
  less: renewal should have happened at 2/3 of the lifetime), expired,
  failing (Ready=False), pending. Without cert-manager the column is hidden.
- **Odnów ochronę:** `POST /api/certificates/{ns}/{name}/renew`, as
  `cmctl renew` (cert-manager/cmctl `pkg/renew`): condition Issuing=True,
  reason ManuallyTriggered, message "Certificate re-issuance manually
  triggered", observedGeneration. Sent as a JSON merge patch of the status
  subresource (RBAC allows `patch` on `certificates/status`, not `update`)
  with the full conditions list and `metadata.resourceVersion` for an
  optimistic lock. The frontend waits until `notAfter` changes and the
  certificate is valid.
- **Phone layout:** below 600 px (`app/usePhone.ts`, `matchMedia` through
  `useSyncExternalStore`; the same width is repeated in `styles/phone.css`)
  `App` renders a different frame: the screen window scrolls inside a
  `100dvh` page, then the message window, then `BottomNav` (four tabs, the
  active one in cursor yellow). No side menu and no "W drodze" panel; the
  party header counts "kłopoty" instead. The party list becomes one link
  per character (`PhoneMember`: portrait 44 px, name, HP, thin bar, worst
  effect; rows with trouble highlighted). On the party screen the message
  window offers quick actions for the first failed pod (Wskrześ, or the
  card for pods without an owner; Dziennik opens the card) and shortens
  its text to what happened. Logout moves to the end of the camp screen.
- **Log (Dziennik):** `party.buildLog` merges events.k8s.io events
  (`TranslateEvent`: BackOff, image failures, Pulling, FailedScheduling,
  Unhealthy, node and certificate events, other Warnings; routine Normal
  events dropped), rollouts from ReplicaSets/ControllerRevisions of the
  last 7 days (new image = "promoted" with the RS image tag, same image =
  "renewed"), and the audit ring. Newest first, 150 entries, in the
  snapshot. Entries carry the character's name, initials and colour; a
  dismissed character is shown by its key. The audit log signals changes,
  merged with cluster changes, so actions show up at once.

## Commands (PowerShell)

```powershell
task            # list tasks
task dev        # Go on :8080 + Vite on :5173, open http://localhost:5173
task build      # bin/teamkube.exe with the frontend embedded
task run        # build and run the single binary on :8080
task check      # golangci-lint, ESLint, tsc, go test, Vitest (same as CI)
```

Local settings go in `.env` (git-ignored, loaded by Task; see
`.env.example`); `task hash-password` makes the hash. Values in single
quotes, because the hash contains `$`.

Environment: `TEAMKUBE_PASSWORD_HASH` (required), `TEAMKUBE_ADDR` (default `:8080`), `TEAMKUBE_LOG_LEVEL`
(`debug|info|warn|error`), `TEAMKUBE_TROUBLE_AFTER` (default `3m`),
`KUBECONFIG`.

## Tests

- Go: grouping, HP, level, effect mapping, event translation, action
  handlers (fake clientset). Lint with golangci-lint (`.golangci.yml`).
- Frontend (Vitest): plurals, relative time, portrait colour from name.
- Accessibility: keyboard focus, Esc closes the confirm dialog and returns
  focus, bars have `aria-label`. Component tests use Testing Library in
  jsdom (`// @vitest-environment jsdom` per file).

## Milestones

0. Start: skeleton, CI, tokens, fonts, fixed frame. **Done.**
1. Party (read only): informers, `/api/snapshot`, `/api/stream` (SSE),
   character list with HP, effects, addresses, "W drodze". Works against the
   real cluster through kubeconfig. **Done**, confirmed on the real cluster.
2. Character card: stats, effects, squad, equipment, pod log (follow).
   **Done.** The "Polecenia" section and "Wskrześ" buttons come with
   milestone 3.
3. Actions: Wskrześ, Odnów siły, Odpraw (confirm dialog), messages, audit.
   **Done** (tested with the fake clientset only). Odnów ochronę comes with
   the map in milestone 5; the audit ring is shown in Dziennik there too.
4. First deployment (not earlier): login, RBAC, Dockerfile, manifests, image
   build on tag in CI. **Done.** Image built on every push, pushed to
   GHCR on `v*` tags (amd64, arm64). Not yet deployed to the real cluster.
5. Camp, Map, Log screens. **Done** (with Odnów ochronę), tested with fake
   clients.
6. Mobile view per `DruzynaTelefon.dc.html`. **Done.**
