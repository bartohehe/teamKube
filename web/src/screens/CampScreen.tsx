import type { NodeView, Pod, Snapshot } from '../api/types';
import { hpPercent } from '../components/Bar';
import { EffectChip } from '../components/EffectChip';
import { ScreenHead } from '../components/ScreenHead';
import { StatRow } from '../components/StatRow';
import { cpuStat, memoryStat } from '../lib/stats';
import { formatSince, pluralForm } from '../text/format';
import { nouns, ui } from '../text/pl';

interface CampScreenProps {
  snapshot: Snapshot | undefined;
  now: Date;
  /** On a phone there is no side menu, so logout lives at the end of the camp. */
  onLogout?: () => void;
}

/** Obóz: the nodes, a free slot while there is one node, and Zaplecze. */
export function CampScreen({ snapshot, now, onLogout }: CampScreenProps) {
  if (!snapshot) return <ScreenHead title={ui.screens.camp} />;
  const { nodes, system, capabilities } = snapshot;

  return (
    <>
      <ScreenHead title={ui.screens.camp} />
      <div className="camp">
        {nodes.map((n) => (
          <NodeCard key={n.name} node={n} now={now} metrics={capabilities.metrics} />
        ))}
        {nodes.length === 1 && (
          <section className="camp__free">
            <h2 className="section-title">{ui.camp.freeSlot}</h2>
            <p className="camp__free-text">{ui.camp.freeSlotText}</p>
            <a className="hostlink" href={ui.camp.freeSlotUrl} target="_blank" rel="noreferrer">
              {ui.camp.freeSlotLink}
            </a>
          </section>
        )}
      </div>
      <Backstage pods={system} now={now} />
      {onLogout && (
        <button type="button" className="cmd camp__logout" onClick={onLogout}>
          <span className="cmd__title">{ui.logout.title}</span>
          <span className="cmd__sub">{ui.logout.sub}</span>
        </button>
      )}
    </>
  );
}

function NodeCard({ node, now, metrics }: { node: NodeView; now: Date; metrics: boolean }) {
  const since = node.since ? formatSince(new Date(node.since), now) : '';
  const { used, capacity } = node.pods;
  return (
    <section className="camp__node">
      <div className="camp__head">
        <span className={node.ready ? 'camp-icon' : 'camp-icon camp-icon--down'} aria-hidden="true">
          <span className="camp-icon__bar" />
          <span className="camp-icon__bar" />
          <span className="camp-icon__light" />
        </span>
        <div className="camp__who">
          <h2 className="camp__name">{node.name}</h2>
          {node.model && <span className="camp__model">{node.model}</span>}
          <span className={node.ready ? 'ok-text' : 'danger-text'}>
            {node.ready ? ui.camp.ready(since) : ui.camp.notReady(since)}
          </span>
        </div>
      </div>
      <StatRow variant="camp" label={ui.camp.stats.cpu} tone="resource" view={cpuStat(node.cpu)} />
      <StatRow variant="camp" label={ui.camp.stats.memory} tone="resource" view={memoryStat(node.memory)} />
      <StatRow variant="camp" label={ui.camp.stats.disk} tone="resource" view={memoryStat(node.disk)} />
      <StatRow
        variant="camp"
        label={ui.camp.stats.pods}
        tone="resource"
        view={{
          percent: capacity > 0 ? hpPercent(used, capacity) : null,
          text: ui.camp.podsText(used, capacity, pluralForm(capacity, nouns.podGenitive)),
        }}
      />
      {!metrics && <p className="hero__hint">{ui.camp.noMetricsHint}</p>}
    </section>
  );
}

function Backstage({ pods, now }: { pods: Pod[]; now: Date }) {
  return (
    <section className="hero__section">
      <h2 className="section-title">{ui.camp.backstage}</h2>
      <p className="section-hint">{pods.length ? ui.camp.backstageHint : ui.camp.backstageEmpty}</p>
      {pods.map((p) => (
        <div key={`${p.namespace}/${p.name}`} className="row">
          <span className="mono row__name">{p.name}</span>
          {p.effect ? <EffectChip effect={p.effect} /> : <span className="ok-text">{ui.party.healthy}</span>}
          <span className="row__meta">
            {ui.camp.restarts(p.restarts)}, {formatSince(new Date(p.since), now)}
          </span>
        </div>
      ))}
    </section>
  );
}
