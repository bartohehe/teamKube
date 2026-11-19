import type { App, Snapshot } from '../api/types';
import { restartingPods, withPanelRestarts } from '../app/actions';
import { useActionsApi } from '../app/useActions';
import { go, heroHref } from '../app/useScreen';
import { Bar, hpPercent, hpTone } from '../components/Bar';
import { EffectChip } from '../components/EffectChip';
import { Portrait } from '../components/Portrait';
import { ScreenHead } from '../components/ScreenHead';
import { count, formatDeployed, pluralForm } from '../text/format';
import { nouns, ui } from '../text/pl';

interface PartyScreenProps {
  snapshot: Snapshot | undefined;
  now: Date;
  /** Compact list for the phone layout. */
  phone?: boolean;
}

/** Drużyna: every character with HP, status effects and address. */
export function PartyScreen({ snapshot, now, phone }: PartyScreenProps) {
  const { records } = useActionsApi();
  if (!snapshot) return <ScreenHead title={ui.screens.party} />;

  // Pods replaced from the panel show "Wstaje: restart z panelu".
  const restarting = restartingPods(records);
  const trouble = snapshot.apps.reduce((sum, a) => sum + a.trouble, 0);

  if (phone) {
    return (
      <>
        <div className="screen__head">
          <h1 className="screen__title">{ui.screens.party}</h1>
          {trouble > 0 ? (
            <span className="screen__summary screen__summary--trouble">{count(trouble, nouns.trouble)}</span>
          ) : (
            <span className="screen__summary">{ui.party.allHealthy}</span>
          )}
        </div>
        <div className="party party--phone">
          {snapshot.apps.map((app) => (
            <PhoneMember key={app.id} app={withPanelRestarts(app, restarting)} />
          ))}
        </div>
      </>
    );
  }
  const summary =
    trouble > 0
      ? `${count(snapshot.apps.length, nouns.app)}, ${count(trouble, nouns.podNeedsAttention)}`
      : ui.party.allHealthy;

  return (
    <>
      <ScreenHead title={ui.screens.party} summary={summary} />
      <div className="party">
        {snapshot.apps.map((app) => (
          <Member key={app.id} app={withPanelRestarts(app, restarting)} now={now} />
        ))}
      </div>
    </>
  );
}

function Member({ app, now }: { app: App; now: Date }) {
  const { ready, total } = app.hp;
  const meta = [
    app.level ? ui.party.level(app.level) : null,
    app.promotedAt ? ui.party.promoted(formatDeployed(new Date(app.promotedAt), now)) : null,
  ]
    .filter(Boolean)
    .join(', ');
  const healthy = total > 0 && ready === total && app.effects.length === 0;
  const address = app.addresses[0];

  return (
    <div className="member">
      {/* Name and portrait open the card; the address is a separate link,
          never nested inside the button. */}
      <button type="button" className="member__open" onClick={() => go(heroHref(app.id))} aria-label={ui.party.openCard(app.name)}>
        <Portrait name={app.name} initials={app.initials} colorIndex={app.colorIndex} size="list" />
        <span className="member__id">
          <span className="member__name">{app.name}</span>
          {meta && <span className="member__meta">{meta}</span>}
        </span>
      </button>

      <div className="member__status">
        <div className="member__hp">
          <span className="bar-label">
            {ui.party.hp} {ready}/{total}
          </span>
          <Bar
            percent={hpPercent(ready, total)}
            tone={hpTone(ready, total)}
            label={ui.party.hpLabel(ready, total, pluralForm(total, nouns.podGenitive))}
          />
        </div>
        <div className="member__effects">
          {app.effects.map((e) => (
            <EffectChip key={`${e.kind}:${e.reason}`} effect={e} />
          ))}
          {healthy && <span className="ok-text">{ui.party.healthy}</span>}
        </div>
      </div>

      {address ? (
        <a className="hostlink member__address" href={address.url}>
          {address.host}
        </a>
      ) : (
        <span className="member__address member__address--none">{ui.party.noAddress}</span>
      )}
    </div>
  );
}

/**
 * A character on the phone (DruzynaTelefon): the whole row is one link to
 * the card, with portrait, name, HP and the worst effect. Rows with
 * trouble are highlighted so they stand out while scrolling.
 */
function PhoneMember({ app }: { app: App }) {
  const { ready, total } = app.hp;
  const worst = app.effects[0];
  const label = `${app.name}, ${ui.hero.hpText(ready, total, pluralForm(total, nouns.podGenitive))}`;
  return (
    <a href={heroHref(app.id)} className={app.trouble > 0 ? 'member-phone member-phone--trouble' : 'member-phone'} aria-label={label}>
      <Portrait name={app.name} initials={app.initials} colorIndex={app.colorIndex} size="phone" />
      <span className="member-phone__body">
        <span className="member-phone__top">
          <span className="member-phone__name">{app.name}</span>
          <span className="member-phone__hp">
            {ui.party.hp} {ready}/{total}
          </span>
        </span>
        <span className="bar-thin">
          <Bar percent={hpPercent(ready, total)} tone={hpTone(ready, total)} label={label} />
        </span>
        {worst && (
          <span>
            <EffectChip effect={worst} />
          </span>
        )}
      </span>
    </a>
  );
}
