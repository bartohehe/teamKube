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

/**
 * How long a state has lasted: "od 12 min", "od 6 dni". "od" takes the
 * genitive, which differs from the plain form only for one day: "od 1 dnia".
 */
export function formatSince(then: Date, now: Date): string {
  const ms = Math.max(0, now.getTime() - then.getTime());
  if (ms >= DAY && ms < 2 * DAY) return `${timeWords.since} ${timeWords.oneDayGenitive}`;
  return `${timeWords.since} ${formatDuration(ms)}`;
}

/** Log time: "21:52" today, otherwise like formatAgo ("wczoraj"). */
export function formatLogTime(then: Date, now: Date): string {
  if (calendarDays(then, now) === 0) return clock.format(then);
  return formatAgo(then, now);
}

const dayMonth = new Intl.DateTimeFormat(LOCALE, { day: 'numeric', month: 'long' });
const dayMonthYear = new Intl.DateTimeFormat(LOCALE, { day: 'numeric', month: 'long', year: 'numeric' });

/** A date: "14 stycznia", with the year only when it is not this year. */
export function formatDate(d: Date, now: Date): string {
  return d.getFullYear() === now.getFullYear() ? dayMonth.format(d) : dayMonthYear.format(d);
}

/** Whole days until a moment, rounded up: 5.2 days -> "6 dni". */
export function formatDaysUntil(then: Date, now: Date): string {
  const days = Math.max(1, Math.ceil((then.getTime() - now.getTime()) / DAY));
  return units.day.format(days);
}

const clockSeconds =new Intl.DateTimeFormat(LOCALE, { hour: '2-digit', minute: '2-digit', second: '2-digit' });

/** Log line time: "21:52:04". */
export function formatClock(d: Date): string {
  return clockSeconds.format(d);
}

const decimal = new Intl.NumberFormat(LOCALE, { maximumFractionDigits: 2 });
const oneDecimal = new Intl.NumberFormat(LOCALE, { maximumFractionDigits: 1 });

/** CPU cores from millicores: 90 -> "0,09", 1500 -> "1,5". */
export function formatCores(milli: number): string {
  return decimal.format(milli / 1000);
}

const MiB = 1024 ** 2;
const GiB = 1024 ** 3;

/** The unit for a byte value: MiB below 1 GiB, GiB above. */
export function byteUnit(bytes: number): 'MiB' | 'GiB' {
  return bytes >= GiB ? 'GiB' : 'MiB';
}

/** Bytes in the given unit, without the unit: "226", "1,5". */
export function formatInUnit(bytes: number, unit: 'MiB' | 'GiB'): string {
  return unit === 'GiB' ? oneDecimal.format(bytes / GiB) : String(Math.round(bytes / MiB));
}

/** Bytes with a binary unit: "512 MiB", "20 GiB", "1,5 GiB". */
export function formatBytes(bytes: number): string {
  const unit = byteUnit(bytes);
  return `${formatInUnit(bytes, unit)} ${unit}`;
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
