import type { Place, Snapshot } from '../api/types';
import { renewBusy } from '../app/actions';
import { useActionsApi } from '../app/useActions';
import { go, heroHref } from '../app/useScreen';
import { ScreenHead } from '../components/ScreenHead';
import { portraitColorFor } from '../lib/portrait';
import { certLine } from '../text/log';
import { ui } from '../text/pl';

interface MapScreenProps {
  snapshot: Snapshot | undefined;
  now: Date;
}

/** Mapa: every address, its character, and its protection (TLS). */
export function MapScreen({ snapshot, now }: MapScreenProps) {
  const actions = useActionsApi();
  if (!snapshot) return <ScreenHead title={ui.screens.map} />;
  const withCerts = snapshot.capabilities.certManager;

  return (
    <>
      <ScreenHead title={ui.screens.map} />
      <section className="hero__section">
        <h2 className="section-title">{ui.map.places}</h2>
        <p className="section-hint">{withCerts ? ui.map.hintCerts : ui.map.hint}</p>
        {snapshot.places.length === 0 && <p className="section-hint">{ui.map.empty}</p>}
        {snapshot.places.map((p) => (
          <PlaceRow
            key={p.host}
            place={p}
            now={now}
            withCerts={withCerts}
            busy={renewBusy(actions.records, p.host)}
            onRenew={() => actions.renew(p)}
          />
        ))}
      </section>
    </>
  );
}

interface PlaceRowProps {
  place: Place;
  now: Date;
  withCerts: boolean;
  busy: boolean;
  onRenew: () => void;
}

function PlaceRow({ place, now, withCerts, busy, onRenew }: PlaceRowProps) {
  const cert = place.certificate ? certLine(place.certificate, now) : null;
  return (
    <div className="row place">
      <a className="hostlink place__host" href={place.url}>
        {place.host}
      </a>
      {place.appId ? (
        <button
          type="button"
          className="place__app"
          // The name in its portrait color ties the address to its character.
          style={{ color: portraitColorFor(place.appName, place.colorIndex) }}
          onClick={() => go(heroHref(place.appId))}
        >
          {place.appName}
        </button>
      ) : (
        <span className="place__app place__app--none">{ui.map.noApp}</span>
      )}
      {withCerts && (
        <span className="place__cert">
          {cert ? (
            cert.tone === 'ok' ? (
              <span className="ok-text">{cert.text}</span>
            ) : (
              <span className={`chip chip--${cert.tone}`}>{cert.text}</span>
            )
          ) : (
            <span className="row__meta">{place.secure ? ui.map.certOther : ui.map.certNone}</span>
          )}
        </span>
      )}
      {withCerts && (
        <span className="place__action">
          {cert?.renewable && (
            <button type="button" className="pbtn" onClick={onRenew} disabled={busy} aria-label={ui.map.renewLabel(place.host)}>
              {ui.map.renew}
            </button>
          )}
        </span>
      )}
    </div>
  );
}
