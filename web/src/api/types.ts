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
}
