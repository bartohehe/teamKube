import { describe, expect, it } from 'vitest';
import {
  byteUnit,
  count,
  formatAgo,
  formatBytes,
  formatClock,
  formatCores,
  formatDeployed,
  formatDuration,
  formatInUnit,
  formatSince,
  formatUptime,
  pluralForm,
} from './format';
import { nouns } from './pl';

// Dates are built from local components, so the tests pass in any time zone.
const now = new Date(2026, 10, 17, 22, 0);
const minutes = (n: number) => new Date(now.getTime() - n * 60_000);
const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;

describe('pluralForm and count', () => {
  it.each([
    [0, '0 podów'],
    [1, '1 pod'],
    [2, '2 pody'],
    [4, '4 pody'],
    [5, '5 podów'],
    [12, '12 podów'],
    [13, '13 podów'],
    [14, '14 podów'],
    [21, '21 podów'],
    [22, '22 pody'],
    [25, '25 podów'],
    [112, '112 podów'],
    [124, '124 pody'],
  ])('%i -> %s', (n, want) => {
    expect(count(n, nouns.pod)).toBe(want);
  });

  it.each([
    [1, 'aplikacja'],
    [3, 'aplikacje'],
    [5, 'aplikacji'],
  ])('apps: %i -> %s', (n, want) => {
    expect(pluralForm(n, nouns.app)).toBe(want);
  });

  it('uses "other" for fractions', () => {
    expect(pluralForm(1.5, nouns.pod)).toBe('poda');
  });
});

describe('formatAgo', () => {
  it.each([
    ['under a minute', new Date(now.getTime() - 20_000), 'teraz'],
    ['future (clock skew)', new Date(now.getTime() + 60_000), 'teraz'],
    ['12 minutes', minutes(12), '12 minut temu'],
    ['3 hours, same day', minutes(180), '3 godziny temu'],
    ['yesterday', new Date(2026, 10, 16, 23, 30), 'wczoraj'],
    ['2 days', new Date(2026, 10, 15, 12, 0), 'przedwczoraj'],
    ['5 days', new Date(2026, 10, 12, 12, 0), '5 dni temu'],
    ['3 weeks', new Date(2026, 9, 27, 12, 0), '3 tygodnie temu'],
    ['2 months', new Date(2026, 8, 10, 12, 0), '2 miesiące temu'],
    ['2 years', new Date(2024, 8, 10, 12, 0), '2 lata temu'],
  ])('%s', (_, then, want) => {
    expect(formatAgo(then, now)).toBe(want);
  });
});

describe('formatDeployed', () => {
  it('shows the clock for today', () => {
    expect(formatDeployed(new Date(2026, 10, 17, 21, 40), now)).toBe('dziś 21:40');
  });
  it('pads the hour', () => {
    expect(formatDeployed(new Date(2026, 10, 17, 9, 5), now)).toBe('dziś 09:05');
  });
  it('falls back to relative days', () => {
    expect(formatDeployed(new Date(2026, 10, 15, 10, 0), now)).toBe('przedwczoraj');
  });
});

describe('formatDuration and formatSince', () => {
  it.each([
    [0, '1 min'],
    [12 * MIN, '12 min'],
    [3 * HOUR + 10 * MIN, '3 godz.'],
    [DAY, '1 dzień'],
    [6 * DAY + 5 * HOUR, '6 dni'],
  ])('%i ms -> %s', (ms, want) => {
    expect(formatDuration(ms)).toBe(want);
  });

  it.each([
    [12 * MIN, 'od 12 min'],
    [3 * HOUR, 'od 3 godz.'],
    [DAY + 5 * HOUR, 'od 1 dnia'],
    [2 * DAY, 'od 2 dni'],
    [6 * DAY, 'od 6 dni'],
  ])('since %i ms -> %s', (ms, want) => {
    expect(formatSince(new Date(now.getTime() - ms), now)).toBe(want);
  });
});

describe('formatUptime', () => {
  it.each([
    [6 * DAY + 14 * HOUR + 3 * MIN, '6 dni 14 godz.'],
    [DAY, '1 dzień 0 godz.'],
    [3 * HOUR + 5 * MIN, '3 godz. 5 min'],
    [12 * MIN, '12 min'],
  ])('%i ms -> %s', (ms, want) => {
    expect(formatUptime(ms)).toBe(want);
  });
});

describe('formatCores', () => {
  it.each([
    [90, '0,09'],
    [500, '0,5'],
    [1000, '1'],
    [1500, '1,5'],
    [0, '0'],
    [3, '0'],
  ])('%i m -> %s', (milli, want) => {
    expect(formatCores(milli)).toBe(want);
  });
});

describe('formatBytes', () => {
  const MiB = 1024 ** 2;
  const GiB = 1024 ** 3;
  it.each([
    [226 * MiB, '226 MiB'],
    [512 * MiB, '512 MiB'],
    [20 * GiB, '20 GiB'],
    [1.5 * GiB, '1,5 GiB'],
    [0, '0 MiB'],
  ])('%i -> %s', (bytes, want) => {
    expect(formatBytes(bytes)).toBe(want);
  });

  it('formats in a fixed unit', () => {
    expect(formatInUnit(226 * MiB, 'MiB')).toBe('226');
    expect(formatInUnit(512 * MiB, 'GiB')).toBe('0,5');
    expect(byteUnit(GiB)).toBe('GiB');
  });
});

describe('formatClock', () => {
  it('shows seconds', () => {
    expect(formatClock(new Date(2026, 10, 17, 21, 52, 4))).toBe('21:52:04');
  });
});
