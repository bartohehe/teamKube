import { formatUptime } from '../text/format';
import { ui } from '../text/pl';

interface JourneyPanelProps {
  /** Uptime of the oldest node in milliseconds; null while unknown. */
  uptimeMs: number | null;
  apps: number | null;
  pods: number | null;
  trouble: number | null;
}

/** "W drodze": the always-visible summary of the whole cluster. */
export function JourneyPanel({ uptimeMs, apps, pods, trouble }: JourneyPanelProps) {
  const show = (n: number | null) => (n == null ? ui.journey.unknown : String(n));
  const troubleClass =
    trouble == null ? undefined : trouble > 0 ? 'journey__trouble--some' : 'journey__trouble--none';

  return (
    <section className="window" aria-label={ui.journey.label}>
      <dl className="journey">
        <dt>{ui.journey.uptime}</dt>
        <dd>{uptimeMs == null ? ui.journey.unknown : formatUptime(uptimeMs)}</dd>
        <dt>{ui.journey.party}</dt>
        <dd>{show(apps)}</dd>
        <dt>{ui.journey.pods}</dt>
        <dd>{show(pods)}</dd>
        <dt>{ui.journey.trouble}</dt>
        <dd className={troubleClass}>{show(trouble)}</dd>
      </dl>
    </section>
  );
}
