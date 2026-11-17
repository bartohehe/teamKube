import { describe, expect, it } from 'vitest';
import { hpPercent, hpTone } from './Bar';

describe('hpTone', () => {
  it.each([
    [3, 3, 'hp-full'],
    [2, 3, 'hp-half'],
    [1, 2, 'hp-half'],
    [1, 3, 'hp-low'],
    [0, 1, 'hp-low'],
    [0, 0, 'hp-full'],
  ])('%i/%i -> %s', (ready, total, want) => {
    expect(hpTone(ready, total)).toBe(want);
  });
});

describe('hpPercent', () => {
  it.each([
    [1, 3, 33],
    [2, 3, 67],
    [0, 0, 0],
    [2, 2, 100],
  ])('%i/%i -> %i', (ready, total, want) => {
    expect(hpPercent(ready, total)).toBe(want);
  });
});
