/**
 * Every Polish UI string lives here. Components import from this module
 * instead of hard-coding text, so wording stays consistent with the game
 * vocabulary in DESIGN.md ("Słownik").
 */
import type { EffectKind } from '../api/types';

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
  /** After "z": 1 z 1 poda, 2 z 3 podów. */
  podGenitive: { one: 'poda', few: 'podów', many: 'podów', other: 'poda' },
  app: { one: 'aplikacja', few: 'aplikacje', many: 'aplikacji', other: 'aplikacji' },
  node: { one: 'węzeł', few: 'węzły', many: 'węzłów', other: 'węzła' },
  /** "2 pody wymagają uwagi": the verb agrees with the number. */
  podNeedsAttention: {
    one: 'pod wymaga uwagi',
    few: 'pody wymagają uwagi',
    many: 'podów wymaga uwagi',
    other: 'poda wymaga uwagi',
  },
} satisfies Record<string, Noun>;

/** Small words used by the formatters in format.ts. */
export const timeWords = {
  today: 'dziś',
  since: 'od',
};

/** Status effects (DESIGN.md, "Efekty statusu"). */
export const effectNames: Record<EffectKind, string> = {
  unconscious: 'Nieprzytomny',
  noEquipment: 'Brak ekwipunku',
  exhausted: 'Wyczerpany',
  badlyEquipped: 'Źle wyposażony',
  rising: 'Wstaje',
  noRoom: 'Brak miejsca w obozie',
  resting: 'Odpoczywa',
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
    campOneNode: '1 węzeł, wolne miejsce',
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

  party: {
    allHealthy: 'Wszyscy w pełni sił',
    healthy: 'W pełni sił',
    hp: 'HP',
    noAddress: 'brak',
    level: (level: string) => `Poziom ${level}`,
    promoted: (when: string) => `awans ${when}`,
    openCard: (name: string) => `Otwórz kartę ${name}`,
    hpLabel: (ready: number, total: number, podGenitive: string) => `HP: ${ready} z ${total} ${podGenitive} działa`,
  },

  hero: {
    back: 'Wróć do drużyny',
  },

  /** What the message window says when no action result is shown. */
  idle: {
    connecting: 'Łączę się z klastrem.',
    offline: 'Straciłem połączenie z panelem. Pokazuję ostatni znany stan i próbuję dalej.',
    partyEmpty: 'W drużynie nikogo jeszcze nie ma. Aplikacje pojawią się tu same, gdy trafią na klaster.',
    partyHealthy: 'Cała drużyna w pełni sił. Nic nie wymaga uwagi.',
    crashLoop: (pod: string, app: string) =>
      `${pod} w ${app} padł i wstaje coraz wolniej (CrashLoopBackOff). Wybierz ${app}, żeby go wskrzesić albo zajrzeć do dziennika.`,
    failed: (pod: string, app: string, reason: string) =>
      `${pod} w ${app} padł (${reason}). Wybierz ${app}, żeby go wskrzesić albo zajrzeć do dziennika.`,
    rising: (pod: string, app: string) => `${pod} w ${app} wciąż wstaje. Jeśli to potrwa, wskrześ go.`,
    noRoom: (pod: string, app: string) => `${pod} w ${app} czeka na miejsce w obozie (Unschedulable).`,
    system: (pod: string, reason: string) => `Kłopot na Zapleczu: ${pod} (${reason}). Szczegóły w Obozie.`,
    heroHealthy: (app: string) => `${app} jest w pełni sił.`,
    heroTrouble: (app: string, effect: string) => `${app} ma kłopot: ${effect}.`,
    heroMissing: 'Nie ma takiej postaci w drużynie. Mogła opuścić klaster.',
    // Placeholders until the screens show real data (milestone 5).
    camp: 'Tu staną węzły klastra i Zaplecze.',
    map: 'Tu staną adresy aplikacji i ich ochrona.',
    log: 'Dziennik pokazuje ostatnie zdarzenia z klastra, od najnowszych.',
  },
} as const;
