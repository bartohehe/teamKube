import { describe, expect, it } from 'vitest';
import { heroHref, menuScreen, parseRoute } from './useScreen';

describe('parseRoute', () => {
  it.each([
    ['', { screen: 'party' }],
    ['#/', { screen: 'party' }],
    ['#/camp', { screen: 'camp' }],
    ['#/log', { screen: 'log' }],
    ['#/nope', { screen: 'party' }],
    ['#/app/logiq/logiq', { screen: 'hero', appId: 'logiq/logiq' }],
    ['#/app/', { screen: 'party' }],
  ])('%j', (hash, want) => {
    expect(parseRoute(hash)).toEqual(want);
  });

  it('round-trips a card link', () => {
    expect(parseRoute(heroHref('mymind/mymind'))).toEqual({ screen: 'hero', appId: 'mymind/mymind' });
  });

  it('marks the party in the menu for a card', () => {
    expect(menuScreen({ screen: 'hero', appId: 'a/b' })).toBe('party');
    expect(menuScreen({ screen: 'map' })).toBe('map');
  });
});
