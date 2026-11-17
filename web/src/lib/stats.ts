import type { Resource } from '../api/types';
import { byteUnit, formatCores, formatInUnit, pluralForm } from '../text/format';
import { nouns, ui } from '../text/pl';

/** What a resource row shows: a bar (or none) and a sentence. */
export interface StatView {
  /** Bar fill 0–100, or null when there is nothing to compare with. */
  percent: number | null;
  text: string;
}

function percentOf(r: Resource): number | null {
  return r.of > 0 ? Math.min(100, Math.round((100 * r.usage) / r.of)) : null;
}

const suffix = (r: Resource) => (r.basis === 'request' ? ui.hero.requestSuffix : '');

/** "0,09 z 0,5 rdzenia", or "0,09 rdzenia" without limits and requests. */
export function cpuStat(r: Resource | null): StatView {
  if (!r) return { percent: null, text: ui.hero.noData };
  const used = formatCores(r.usage);
  if (r.of <= 0) return { percent: null, text: `${used} ${pluralForm(r.usage / 1000, nouns.core)}` };
  const of = r.of / 1000;
  return { percent: percentOf(r), text: `${used} z ${formatCores(r.of)} ${pluralForm(of, nouns.coreGenitive)}${suffix(r)}` };
}

/** "226 z 512 MiB", both numbers in the unit of the larger one. */
export function memoryStat(r: Resource | null): StatView {
  if (!r) return { percent: null, text: ui.hero.noData };
  const unit = byteUnit(Math.max(r.usage, r.of));
  const used = formatInUnit(r.usage, unit);
  if (r.of <= 0) return { percent: null, text: `${used} ${unit}` };
  return { percent: percentOf(r), text: `${used} z ${formatInUnit(r.of, unit)} ${unit}${suffix(r)}` };
}
