/**
 * Every Polish UI string lives here. Components import from this module
 * instead of hard-coding text, so wording stays consistent with the game
 * vocabulary in DESIGN.md ("Słownik").
 */

/** Polish plural forms, keyed by Intl.PluralRules categories. */
export interface Noun {
  /** 1 pod */
  one: string;
  /** 2–4, 22–24 … pody */
  few: string;
  /** 0, 5–21, 25 … podów */
  many: string;
  /** fractions: 1,5 poda */
  other: string;
}

export const nouns = {
  pod: { one: 'pod', few: 'pody', many: 'podów', other: 'poda' },
  app: { one: 'aplikacja', few: 'aplikacje', many: 'aplikacji', other: 'aplikacji' },
  node: { one: 'węzeł', few: 'węzły', many: 'węzłów', other: 'węzła' },
} satisfies Record<string, Noun>;

/** Small words used by the formatters in format.ts. */
export const timeWords = {
  today: 'dziś',
  since: 'od',
};

export const ui = {
  documentTitle: 'Drużyna',

  menu: {
    label: 'Menu główne',
    party: 'Drużyna',
    camp: 'Obóz',
    map: 'Mapa',
    log: 'Dziennik',
  },
  menuSub: {
    map: 'Adresy i ochrona',
    log: 'Ostatnie zdarzenia',
  },

  journey: {
    label: 'Stan wyprawy',
    uptime: 'W drodze',
    party: 'Drużyna',
    pods: 'Pody',
    trouble: 'Kłopoty',
    unknown: '—',
  },

  screens: {
    party: 'Drużyna',
    camp: 'Obóz',
    map: 'Mapa',
    log: 'Dziennik',
  },

  /** What the message window says when no action result is shown. */
  idleMessage: {
    // Milestone 0 placeholders, replaced once the screens show real data.
    party: 'Tu stanie drużyna, gdy panel połączy się z klastrem.',
    camp: 'Tu staną węzły klastra i Zaplecze.',
    map: 'Tu staną adresy aplikacji i ich ochrona.',
    log: 'Dziennik pokazuje ostatnie zdarzenia z klastra, od najnowszych.',
  },
} as const;
