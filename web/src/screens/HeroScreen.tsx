import type { Snapshot } from '../api/types';
import { go, screenHref } from '../app/useScreen';
import { Portrait } from '../components/Portrait';
import { ui } from '../text/pl';

interface HeroScreenProps {
  appId: string;
  snapshot: Snapshot | undefined;
}

/**
 * Karta postaci. Milestone 1 shows only who it is; stats, squad,
 * equipment and the pod log arrive in milestone 2.
 */
export function HeroScreen({ appId, snapshot }: HeroScreenProps) {
  const app = snapshot?.apps.find((a) => a.id === appId);

  return (
    <>
      <div className="hero__top">
        <button type="button" className="pbtn" onClick={() => go(screenHref('party'))}>
          {ui.hero.back}
        </button>
      </div>
      {app && (
        <div className="hero__head">
          <Portrait name={app.name} initials={app.initials} colorIndex={app.colorIndex} size="hero" />
          <h1 className="hero__name">{app.name}</h1>
        </div>
      )}
    </>
  );
}
