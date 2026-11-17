import { useState } from 'react';
import { podLogURL } from '../api/podLog';
import type { App, Pod, Snapshot } from '../api/types';
import { go, screenHref } from '../app/useScreen';
import { Bar, hpPercent, hpTone } from '../components/Bar';
import { EffectChip } from '../components/EffectChip';
import { LogView } from '../components/LogView';
import { Portrait } from '../components/Portrait';
import { cpuStat, memoryStat, type StatView } from '../lib/stats';
import { formatBytes, formatDeployed, formatSince, pluralForm } from '../text/format';
import { nouns, ui } from '../text/pl';

interface HeroScreenProps {
  appId: string;
  snapshot: Snapshot | undefined;
  now: Date;
}

/** Karta postaci: stats, effects, squad, equipment and the pod log. */
export function HeroScreen({ appId, snapshot, now }: HeroScreenProps) {
  const app = snapshot?.apps.find((a) => a.id === appId);
  const [picked, setPicked] = useState<string | null>(null);

  const back = (
    <button type="button" className="pbtn" onClick={() => go(screenHref('party'))}>
      {ui.hero.back}
    </button>
  );
  if (!app || !snapshot) return <div className="hero__top">{back}</div>;

  // The pod whose log is shown: the one the user picked while it still
  // exists, else the first pod with a problem, else the first pod.
  const selected =
    app.pods.find((p) => p.name === picked) ?? app.pods.find((p) => p.effect !== null) ?? app.pods[0];
  const address = app.addresses[0];
  const healthy = app.hp.total > 0 && app.hp.ready === app.hp.total && app.effects.length === 0;

  return (
    <>
      <div className="hero__top">
        {back}
        {address && (
          <a className="hostlink" href={address.url}>
            {ui.hero.visit(address.host)}
          </a>
        )}
      </div>

      <HeroHead app={app} now={now} metrics={snapshot.capabilities.metrics} />

      <div className="hero__effects">
        {app.effects.map((e) => (
          <EffectChip key={`${e.kind}:${e.reason}`} effect={e} />
        ))}
        {healthy && <span className="ok-text">{ui.party.healthy}</span>}
      </div>

      <div className="hero__grid">
        <Squad pods={app.pods} selected={selected?.name} onPick={setPicked} now={now} />
        <Equipment app={app} />
      </div>

      {selected && <PodLog key={selected.name} pod={selected} />}
    </>
  );
}

function HeroHead({ app, now, metrics }: { app: App; now: Date; metrics: boolean }) {
  const { ready, total } = app.hp;
  const line = [
    app.level ? ui.hero.level(app.level) : null,
    app.promotedAt ? ui.hero.promoted(formatDeployed(new Date(app.promotedAt), now)) : null,
  ]
    .filter(Boolean)
    .join(', ');

  return (
    <div className="hero__head">
      <Portrait name={app.name} initials={app.initials} colorIndex={app.colorIndex} size="hero" />
      <div className="hero__who">
        <h1 className="hero__name">{app.name}</h1>
        {line && <span className="hero__line">{line}</span>}
        <span className="hero__ns">
          {ui.hero.namespace} <span className="mono">{app.namespace}</span>
        </span>
      </div>
      <div className="hero__stats">
        <StatRow
          label={ui.hero.stats.hp}
          tone={hpTone(ready, total)}
          view={{ percent: hpPercent(ready, total), text: ui.hero.hpText(ready, total, pluralForm(total, nouns.podGenitive)) }}
        />
        <StatRow label={ui.hero.stats.cpu} tone="resource" view={cpuStat(app.cpu)} />
        <StatRow label={ui.hero.stats.memory} tone="resource" view={memoryStat(app.memory)} />
        {!metrics && <p className="hero__hint">{ui.hero.noMetricsHint}</p>}
      </div>
    </div>
  );
}

function StatRow({ label, tone, view }: { label: string; tone: Parameters<typeof Bar>[0]['tone']; view: StatView }) {
  return (
    <div className="stat">
      <span className="stat__label">{label}</span>
      {/* Without anything to compare with, the bar stays empty; the
          sentence next to it carries the value. */}
      <Bar percent={view.percent ?? 0} tone={tone} label={`${label}: ${view.text}`} />
      <span className="stat__text">{view.text}</span>
    </div>
  );
}

interface SquadProps {
  pods: Pod[];
  selected: string | undefined;
  onPick: (name: string) => void;
  now: Date;
}

function Squad({ pods, selected, onPick, now }: SquadProps) {
  return (
    <section className="hero__section">
      <h2 className="section-title">{ui.hero.squad}</h2>
      <p className="section-hint">{pods.length ? ui.hero.squadHint : ui.hero.squadEmpty}</p>
      {pods.map((p) => {
        const since = formatSince(new Date(p.since), now);
        const meta = [ui.hero.restarts(p.restarts), p.ready ? ui.hero.running(since) : since, p.node ? ui.hero.node(p.node) : null]
          .filter(Boolean)
          .join(', ');
        const isSelected = p.name === selected;
        return (
          <div key={p.name} className={isSelected ? 'pod pod--selected' : 'pod'}>
            <button type="button" className="pod__open" onClick={() => onPick(p.name)} aria-pressed={isSelected}>
              <span className="mono pod__name">{p.name}</span>
              <span className="pod__state">
                {p.effect ? <EffectChip effect={p.effect} /> : <span className="ok-text">{ui.party.healthy}</span>}
                <span className="pod__meta">{meta}</span>
              </span>
            </button>
          </div>
        );
      })}
    </section>
  );
}

function Equipment({ app }: { app: App }) {
  return (
    <section className="hero__section">
      <h2 className="section-title">{ui.hero.equipment}</h2>
      <dl className="equipment">
        <dt>{ui.hero.image}</dt>
        <dd className="mono equipment__mono">
          {app.images.length ? app.images.map((i) => <span key={i}>{i}</span>) : ui.hero.none}
        </dd>
        <dt>{ui.hero.disk}</dt>
        <dd>
          {app.volumes.length
            ? app.volumes.map((v) => (
                <span key={v.name}>
                  {v.bytes > 0 ? `${v.name}, ${formatBytes(v.bytes)}` : v.name}
                </span>
              ))
            : ui.hero.none}
        </dd>
        <dt>{ui.hero.address}</dt>
        <dd>
          {app.addresses.length
            ? app.addresses.map((a) => (
                <a key={a.host} className="hostlink" href={a.url}>
                  {a.host}
                </a>
              ))
            : ui.hero.none}
        </dd>
        <dt>{ui.hero.secrets}</dt>
        <dd>{app.secrets > 0 ? ui.hero.secretsCount(app.secrets) : ui.hero.none}</dd>
      </dl>
    </section>
  );
}

/** Dziennik poda, with a container picker and the previous run after a crash. */
function PodLog({ pod }: { pod: Pod }) {
  const [picked, setPicked] = useState<string | null>(null);
  const container = pod.containers.find((c) => c.name === picked) ?? pod.containers[0];

  return (
    <section className="hero__section">
      <h2 className="section-title">{ui.hero.log}</h2>
      <span className="mono hero__pod-name">{pod.name}</span>

      {pod.containers.length > 1 && (
        <div className="picker" role="group" aria-label={ui.hero.container}>
          {pod.containers.map((c) => (
            <button
              key={c.name}
              type="button"
              className="pbtn"
              aria-pressed={c.name === container?.name}
              onClick={() => setPicked(c.name)}
            >
              {c.name}
            </button>
          ))}
        </div>
      )}

      {container?.crashed && (
        <>
          <h3 className="log-title">{ui.hero.previousRun}</h3>
          <LogView
            key={`prev:${container.name}`}
            url={podLogURL(pod.namespace, pod.name, container.name, true)}
            label={`${ui.hero.previousRun}: ${pod.name}`}
          />
          <h3 className="log-title">{ui.hero.currentRun}</h3>
        </>
      )}
      {container && (
        <LogView
          key={`cur:${container.name}`}
          url={podLogURL(pod.namespace, pod.name, container.name, false)}
          label={`${ui.hero.log}: ${pod.name}`}
        />
      )}
    </section>
  );
}
