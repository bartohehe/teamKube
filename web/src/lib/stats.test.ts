import { describe, expect, it } from 'vitest';
import type { Resource } from '../api/types';
import { cpuStat, memoryStat } from './stats';

const MiB = 1024 ** 2;
const GiB = 1024 ** 3;
const r = (usage: number, of: number, basis: Resource['basis'] = of > 0 ? 'limit' : ''): Resource => ({ usage, of, basis });

describe('cpuStat', () => {
  it.each([
    ['no data', null, null, 'brak danych'],
    ['limit', r(90, 500), 18, '0,09 z 0,5 rdzenia'],
    ['one core', r(240, 1000), 24, '0,24 z 1 rdzenia'],
    ['six cores', r(1900, 6000), 32, '1,9 z 6 rdzeni'],
    ['request basis', r(30, 100, 'request'), 30, '0,03 z 0,1 rdzenia (request)'],
    ['over the limit', r(800, 500), 100, '0,8 z 0,5 rdzenia'],
    ['usage alone', r(90, 0), null, '0,09 rdzenia'],
    ['two whole cores alone', r(2000, 0), null, '2 rdzenie'],
  ])('%s', (_, res, percent, text) => {
    expect(cpuStat(res)).toEqual({ percent, text });
  });
});

describe('memoryStat', () => {
  it.each([
    ['no data', null, null, 'brak danych'],
    ['MiB', r(226 * MiB, 512 * MiB), 44, '226 z 512 MiB'],
    ['GiB limit', r(378 * MiB, GiB), 37, '0,4 z 1 GiB'],
    ['usage alone', r(134 * MiB, 0), null, '134 MiB'],
  ])('%s', (_, res, percent, text) => {
    expect(memoryStat(res)).toEqual({ percent, text });
  });
});
