import type { Effect } from '../api/types';
import { PANEL_RESTART } from '../app/actions';
import { effectNames, panelRestartReason } from './pl';

/** Chip text, "Efekt: powód", e.g. "Nieprzytomny: CrashLoopBackOff". */
export function effectText(effect: Effect): string {
  const reason = effect.reason === PANEL_RESTART ? panelRestartReason : effect.reason;
  return `${effectNames[effect.kind]}: ${reason}`;
}
