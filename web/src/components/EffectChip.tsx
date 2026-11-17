import type { Effect } from '../api/types';
import { effectText } from '../text/effects';

/** Status effect chip: "Nieprzytomny: CrashLoopBackOff". */
export function EffectChip({ effect }: { effect: Effect }) {
  return <span className={`chip chip--${effect.severity}`}>{effectText(effect)}</span>;
}
