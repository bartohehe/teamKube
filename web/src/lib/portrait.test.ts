import { describe, expect, it } from 'vitest';
import { PORTRAIT_COUNT, portraitColor, portraitColorFor, portraitIndex } from './portrait';

describe('portraitIndex', () => {
  const names = ['MyMind', 'LogiQ', 'GameLogg', 'Portal kursów', 'AdGuard Home', '', 'a'];

  it.each(names)('is stable and in range for %j', (name) => {
    const i = portraitIndex(name);
    expect(i).toBe(portraitIndex(name));
    expect(Number.isInteger(i)).toBe(true);
    expect(i).toBeGreaterThanOrEqual(0);
    expect(i).toBeLessThan(PORTRAIT_COUNT);
  });

  it('matches known FNV-1a values', () => {
    // FNV-1a("") is the offset basis 0x811c9dc5 = 2166136261; 2166136261 % 8 = 5.
    expect(portraitIndex('')).toBe(5);
    // FNV-1a("a") = 0xe40c292c = 3826002220; 3826002220 % 8 = 4.
    expect(portraitIndex('a')).toBe(4);
  });

  it('spreads names over several colours', () => {
    const used = new Set(Array.from({ length: 64 }, (_, i) => portraitIndex(`app-${i}`)));
    expect(used.size).toBe(PORTRAIT_COUNT);
  });
});

describe('portraitColorFor', () => {
  it.each([
    ['explicit index wins', 'LogiQ', 2, 'var(--color-portrait-3)'],
    ['null falls back to name', 'a', null, 'var(--color-portrait-5)'],
    ['out of range falls back to name', 'a', 8, 'var(--color-portrait-5)'],
    ['negative falls back to name', 'a', -1, 'var(--color-portrait-5)'],
  ])('%s', (_, name, index, want) => {
    expect(portraitColorFor(name, index)).toBe(want);
  });

  it('maps index to a token', () => {
    expect(portraitColor(0)).toBe('var(--color-portrait-1)');
    expect(portraitColor(7)).toBe('var(--color-portrait-8)');
  });
});
