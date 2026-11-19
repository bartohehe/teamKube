/**
 * The JSON sent by /api/snapshot and /api/stream. Mirrors
 * internal/party/types.go; keep both in sync.
 *
 * The backend sends kinds, reasons and numbers only. All wording happens in
 * src/text.
 */

export type Severity = 'failed' | 'pending' | 'stopped';

export type EffectKind =
  | 'unconscious'
  | 'noEquipment'
  | 'exhausted'
  | 'badlyEquipped'
  | 'rising'
  | 'noRoom'
  | 'resting';

export interface Effect {
  kind: EffectKind;
  severity: Severity;
  /** Raw Kubernetes reason, e.g. "CrashLoopBackOff". */
  reason: string;
}

export interface Pod {
  name: string;
  namespace: string;
  node: string;
  ready: boolean;
  restarts: number;
  /** RFC 3339 timestamp. */
  createdAt: string;
  effect: Effect | null;
  /** When the pod entered its current state (RFC 3339). */
  since: string;
  trouble: boolean;
  containers: Container[];
  /** A controller owns the pod and will replace it after Wskrześ. */
  owned: boolean;
}

export interface WorkloadRef {
  kind: 'Deployment' | 'StatefulSet' | 'DaemonSet' | 'CronJob';
  name: string;
}

export interface Container {
  name: string;
  /** The previous run failed: its log (previous=true) explains the crash. */
  crashed: boolean;
}

/** Usage against limits or requests: CPU in millicores, memory in bytes. */
export interface Resource {
  usage: number;
  /** Sum of limits or requests; 0 when not set on every container. */
  of: number;
  basis: 'limit' | 'request' | '';
}

export interface Volume {
  name: string;
  bytes: number;
}

export interface Address {
  host: string;
  url: string;
}

export interface App {
  /** "<namespace>/<group key>" */
  id: string;
  namespace: string;
  key: string;
  name: string;
  initials: string;
  /** Portrait palette index from the druzyna/color annotation. */
  colorIndex: number | null;
  level: string;
  promotedAt: string | null;
  hp: { ready: number; total: number };
  effects: Effect[];
  trouble: number;
  addresses: Address[];
  pods: Pod[];
  /** Null means no data: no metrics-server, or no sample yet. */
  cpu: Resource | null;
  memory: Resource | null;
  images: string[];
  volumes: Volume[];
  /** Number of Secrets referenced by the pod specs; never their contents. */
  secrets: number;
  /** Controllers restarted by Odnów siły and deleted by Odpraw. */
  workloads: WorkloadRef[];
}

export interface Journey {
  /** When the oldest node became Ready (RFC 3339). */
  since: string | null;
  nodes: number;
  apps: number;
  pods: number;
  trouble: number;
}

export interface Capabilities {
  metrics: boolean;
  gatewayApi: boolean;
  certManager: boolean;
}

export interface Snapshot {
  journey: Journey;
  apps: App[];
  system: Pod[];
  capabilities: Capabilities;
  nodes: NodeView[];
  places: Place[];
  /** Dziennik, newest first. */
  log: LogEntry[];
}

/** A node: one camp. */
export interface NodeView {
  name: string;
  ready: boolean;
  /** When Ready last changed (RFC 3339). */
  since: string | null;
  model: string;
  /** CPU millicores and memory bytes against allocatable; disk bytes. */
  cpu: Resource | null;
  memory: Resource | null;
  disk: Resource | null;
  pods: { used: number; capacity: number };
}

export type CertState = 'valid' | 'expiring' | 'expired' | 'failing' | 'pending';

export interface CertView {
  namespace: string;
  name: string;
  notAfter: string | null;
  state: CertState;
  /** Reason of the Ready condition, e.g. "Failed". */
  reason: string;
}

/** An address on the map. */
export interface Place {
  host: string;
  url: string;
  secure: boolean;
  /** Empty when no character owns the address. */
  appId: string;
  appName: string;
  initials: string;
  colorIndex: number | null;
  certificate: CertView | null;
}

export type LogKind =
  | 'promoted'
  | 'renewed'
  | 'crashed'
  | 'noEquipment'
  | 'rising'
  | 'noRoom'
  | 'unhealthy'
  | 'nodeReady'
  | 'nodeNotReady'
  | 'nodeJoined'
  | 'nodeRebooted'
  | 'certIssued'
  | 'warning'
  | 'action';

/** One line of the Dziennik. See internal/party/log.go. */
export interface LogEntry {
  at: string;
  kind: LogKind;
  severity: Severity | 'ok';
  appId: string;
  appName: string;
  initials: string;
  colorIndex: number | null;
  node: string;
  /** "pod/name", "deployment/name", ... */
  object: string;
  reason: string;
  note: string;
  count: number;
  level: string;
  /** For panel actions: revive, restart, dismiss, renew. */
  action: string;
  error: string;
  changed: string[];
}
