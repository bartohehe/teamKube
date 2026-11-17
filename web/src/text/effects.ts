import type { Effect } from '../api/types';
import { effectNames } from './pl';

/** Chip text, "Efekt: powód", e.g. "Nieprzytomny: CrashLoopBackOff". */
export function effectText(effect: Effect): string {
  return `${effectNames[effect.kind]}: ${effect.reason}`;
}
