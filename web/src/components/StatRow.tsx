import type { StatView } from '../lib/stats';
import { Bar, type BarTone } from './Bar';

interface StatRowProps {
  label: string;
  tone: BarTone;
  view: StatView;
  /** "wide" gives the label more room (camp: "Miejsca"). */
  variant?: 'hero' | 'camp';
}

/** A labelled bar with its value: "Procesor [====    ] 0,09 z 0,5 rdzenia". */
export function StatRow({ label, tone, view, variant = 'hero' }: StatRowProps) {
  return (
    <div className={`stat stat--${variant}`}>
      <span className="stat__label">{label}</span>
      {/* Without anything to compare with, the bar stays empty; the
          sentence next to it carries the value. */}
      <Bar percent={view.percent ?? 0} tone={tone} label={`${label}: ${view.text}`} />
      <span className="stat__text">{view.text}</span>
    </div>
  );
}
