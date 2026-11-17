/**
 * The one place for Polish plural forms and relative time.
 *
 * Everything goes through the Intl APIs, so the grammar (1 pod, 2 pody,
 * 5 podów; "wczoraj", "3 tygodnie temu") comes from CLDR data rather than
 * from hand-written rules.
 */
import { timeWords, type Noun } from './pl';

const LOCALE = 'pl';

const pluralRules = new Intl.PluralRules(LOCALE);
const relative = new Intl.RelativeTimeFormat(LOCALE, { numeric: 'auto' });
const clock = new Intl.DateTimeFormat(LOCALE, { hour: '2-digit', minute: '2-digit' });
const units = {
  minute: new Intl.NumberFormat(LOCALE, { style: 'unit', unit: 'minute', unitDisplay: 'short' }),
  hour: new Intl.NumberFormat(LOCALE, { style: 'unit', unit: 'hour', unitDisplay: 'short' }),
  day: new Intl.NumberFormat(LOCALE, { style: 'unit', unit: 'day', unitDisplay: 'short' }),
};

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** The noun form that goes with n: pluralForm(5, nouns.pod) === 'podów'. */
export function pluralForm(n: number, noun: Noun): string {
  const category = pluralRules.select(n);
  // Polish uses only one, few, many and other.
  return category === 'one' || category === 'few' || category === 'many' ? noun[category] : noun.other;
}

/** A number with its noun: count(2, nouns.pod) === '2 pody'. */
export function count(n: number, noun: Noun): string {
  return `${n} ${pluralForm(n, noun)}`;
}

/** Local midnight of the day containing d, in milliseconds. */
function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

/** Whole calendar days from then to now. Rounding absorbs DST shifts. */
function calendarDays(then: Date, now: Date): number {
  return Math.round((startOfDay(now) - startOfDay(then)) / DAY);
}

/**
 * Time since a past moment: "teraz", "12 minut temu", "wczoraj",
 * "3 tygodnie temu". Moments in the future (clock skew) count as now.
 */
export function formatAgo(then: Date, now: Date): string {
  const diff = now.getTime() - then.getTime();
  if (diff < MINUTE) return relative.format(0, 'second');
  if (diff < HOUR) return relative.format(-Math.floor(diff / MINUTE), 'minute');

  const days = calendarDays(then, now);
  if (days === 0) return relative.format(-Math.floor(diff / HOUR), 'hour');
  if (days < 7) return relative.format(-days, 'day');
  if (days < 30) return relative.format(-Math.floor(days / 7), 'week');
  if (days < 365) return relative.format(-Math.floor(days / 30), 'month');
  return relative.format(-Math.floor(days / 365), 'year');
}

/** A deployment time: "dziś 21:40" for today, otherwise like formatAgo. */
export function formatDeployed(then: Date, now: Date): string {
  if (calendarDays(then, now) === 0) return `${timeWords.today} ${clock.format(then)}`;
  return formatAgo(then, now);
}

/** A rounded duration in its largest unit: "12 min", "3 godz.", "6 dni". */
export function formatDuration(ms: number): string {
  if (ms < HOUR) return units.minute.format(Math.max(1, Math.floor(ms / MINUTE)));
  if (ms < DAY) return units.hour.format(Math.floor(ms / HOUR));
  return units.day.format(Math.floor(ms / DAY));
}

/** How long a state has lasted: "od 12 min". */
export function formatSince(then: Date, now: Date): string {
  return `${timeWords.since} ${formatDuration(Math.max(0, now.getTime() - then.getTime()))}`;
}

/** Uptime with two units: "6 dni 14 godz.", "3 godz. 5 min", "12 min". */
export function formatUptime(ms: number): string {
  const days = Math.floor(ms / DAY);
  const hours = Math.floor((ms % DAY) / HOUR);
  const minutes = Math.floor((ms % HOUR) / MINUTE);
  if (days > 0) return `${units.day.format(days)} ${units.hour.format(hours)}`;
  if (hours > 0) return `${units.hour.format(hours)} ${units.minute.format(minutes)}`;
  return units.minute.format(minutes);
}
