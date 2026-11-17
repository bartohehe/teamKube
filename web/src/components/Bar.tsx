export type BarTone = 'hp-full' | 'hp-half' | 'hp-low' | 'resource';

interface BarProps {
  /** Fill from 0 to 100. */
  percent: number;
  tone: BarTone;
  /** Spoken by screen readers; must contain the numbers. */
  label: string;
}

/** A 14 px bar. Always paired with a visible number next to it. */
export function Bar({ percent, tone, label }: BarProps) {
  const width = Math.max(0, Math.min(100, percent));
  return (
    <span className="bar" role="img" aria-label={label}>
      <span className={`bar__fill bar__fill--${tone}`} style={{ width: `${width}%` }} />
    </span>
  );
}

/** HP colour: full at 100%, half from 50%, low below 50%. */
export function hpTone(ready: number, total: number): BarTone {
  if (total === 0 || ready >= total) return 'hp-full';
  return ready / total >= 0.5 ? 'hp-half' : 'hp-low';
}

/** Whole percent of ready pods; 0 for an empty squad. */
export function hpPercent(ready: number, total: number): number {
  return total === 0 ? 0 : Math.round((100 * ready) / total);
}
