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
  /** "0,09 rdzenia", "2 rdzenie" */
  core: { one: 'rdzeń', few: 'rdzenie', many: 'rdzeni', other: 'rdzenia' },
  /** After "z": "z 1 rdzenia", "z 6 rdzeni", "z 0,5 rdzenia". */
  coreGenitive: { one: 'rdzenia', few: 'rdzeni', many: 'rdzeni', other: 'rdzenia' },
  /** "Usuwa 2 zasoby" */
  resource: { one: 'zasób', few: 'zasoby', many: 'zasobów', other: 'zasobu' },
  /** "2 kłopoty" (the phone party header) */
  trouble: { one: 'kłopot', few: 'kłopoty', many: 'kłopotów', other: 'kłopotu' },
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
  /** "od 1 dnia" */
  oneDayGenitive: '1 dnia',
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

/** Reason shown for pods restarted from the panel: "Wstaje: restart z panelu". */
export const panelRestartReason = 'restart z panelu';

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

  camp: {
    ready: (since: string) => `Gotowy, w drodze ${since}`,
    notReady: (since: string) => `Nie odpowiada ${since}`,
    stats: { cpu: 'Procesor', memory: 'Pamięć', disk: 'Dysk', pods: 'Miejsca' },
    podsText: (used: number, capacity: number, podGenitive: string) => `${used} z ${capacity} ${podGenitive}`,
    noMetricsHint: 'Klaster nie ma metrics-servera; po jego instalacji pojawi się tu zużycie procesora i pamięci.',
    freeSlot: 'Wolne miejsce w obozie',
    freeSlotText: 'Dołącz do klastra kolejny mini PC z Talosem. Pojawi się tutaj sam, razem ze swoimi podami.',
    freeSlotLink: 'Jak dołączyć węzeł',
    freeSlotUrl: 'https://www.talos.dev/',
    backstage: 'Zaplecze',
    backstageHint: 'Pody systemowe z kube-system. Dbają o to, żeby drużyna w ogóle mogła działać.',
    backstageEmpty: 'Na Zapleczu nie ma podów.',
    restarts: (n: number) => `Restarty ${n}`,
  },

  map: {
    places: 'Lokacje',
    hint: 'Adresy wystawione przez Ingress i HTTPRoute.',
    hintCerts: 'Adresy wystawione przez Ingress i HTTPRoute. Ochrona to certyfikat TLS z cert-managera.',
    empty: 'Żaden Ingress ani HTTPRoute nie wystawia jeszcze adresu.',
    noApp: 'bez postaci',
    certValid: (date: string) => `Ochrona do ${date}`,
    certExpiring: (days: string) => `Ochrona wygasa za ${days}`,
    certExpired: 'Ochrona wygasła',
    certFailing: (reason: string) => `Ochrona nie działa: ${reason}`,
    certPending: 'Ochrona w przygotowaniu',
    certNone: 'Bez ochrony',
    certOther: 'Ochrona spoza cert-managera',
    renew: 'Odnów ochronę',
    renewLabel: (host: string) => `Odnów ochronę ${host}`,
  },

  log: {
    filter: 'Filtr',
    all: 'Wszystko',
    trouble: 'Tylko kłopoty',
    empty: 'W dzienniku nic jeszcze nie ma.',
    emptyTrouble: 'Żadnych kłopotów w dzienniku.',
    camp: 'OB',
    promoted: (app: string, level: string) => (level ? `${app} awansował na poziom ${level}` : `${app} awansował`),
    promotedDetail: (object: string) => `${object}, nowa wersja obrazu`,
    renewed: (app: string) => `${app} odnowił siły`,
    renewedDetail: (object: string) => `${object}, te same pody od nowa`,
    crashed: (pod: string, count: number) => (count > 1 ? `${pod} padł po raz ${count}.` : `${pod} padł`),
    noEquipment: (pod: string) => `${pod} nie może pobrać ekwipunku`,
    rising: (pod: string) => `${pod} wstaje`,
    noRoom: (pod: string) => `${pod} czeka na miejsce w obozie`,
    unhealthy: (pod: string) => `${pod} nie przechodzi próby zdrowia`,
    nodeReady: (node: string) => `${node} gotowy`,
    nodeNotReady: (node: string) => `${node} nie odpowiada`,
    nodeJoined: (node: string) => `${node} dołączył do obozu`,
    nodeRebooted: (node: string) => `${node} wstał po restarcie`,
    certIssued: (name: string) => `Ochrona ${name} odnowiona`,
    warning: (object: string, reason: string) => `${object}: ${reason}`,
    revived: (pod: string) => `${pod} wskrzeszony`,
    revivedDetail: 'pod usunięty i utworzony od nowa',
    restarted: (app: string) => `${app} odnowił siły`,
    restartedDetail: (list: string) => `odnowiono ${list}`,
    dismissed: (app: string) => `${app} opuścił drużynę`,
    dismissedDetail: (list: string) => `usunięto ${list}`,
    certRenewed: (name: string) => `Ochrona ${name} odnowiona na żądanie`,
    fromPanel: 'z panelu',
    actionFailed: (what: string) => `Nie udało się: ${what}`,
    errorDetail: (code: string) => `błąd: ${code}`,
  },

  login: {
    title: 'Drużyna',
    intro: 'Panel klastra jest zamknięty. Podaj hasło, żeby wejść.',
    password: 'Hasło',
    submit: 'Zaloguj się',
    submitSub: 'Sesja trwa do tygodnia, dopóki z niej korzystasz',
    idle: 'Panel czeka na hasło.',
    checking: 'Sprawdzam hasło.',
    badPassword: 'Złe hasło. Spróbuj jeszcze raz.',
    tooMany: (wait: string) => `Za dużo nieudanych prób. Spróbuj ponownie za ${wait}.`,
    network: 'Brak połączenia z panelem. Sprawdź, czy działa, i spróbuj jeszcze raz.',
    other: 'Panel nie przyjął logowania. Spróbuj za chwilę.',
    connecting: 'Łączę się z panelem.',
    expired: 'Sesja wygasła. Zaloguj się ponownie.',
  },

  logout: {
    title: 'Wyloguj się',
    sub: 'Kończy sesję w tej przeglądarce',
  },

  /** Commands, dialogs and their results (DESIGN.md, "Słownik"). */
  actions: {
    commands: 'Polecenia',
    revive: 'Wskrześ',
    reviveSub: (pod: string) => `Restartuje pod ${pod}`,
    restart: 'Odnów siły',
    restartSub: 'Restartuje wszystkie pody aplikacji, po kolei',
    visit: (name: string) => `Odwiedź ${name}`,
    visitSub: (host: string) => `Otwiera ${host}`,
    dismiss: 'Odpraw z drużyny',
    dismissSub: 'Usuwa aplikację z klastra. Dane na dyskach zostają',

    dismissTitle: (app: string) => `Odprawić ${app} z drużyny?`,
    dismissText: (count: string, list: string) =>
      `Usuwa ${count} (${list}) i wszystkie ich pody. Dyski i dane zostają. Tego nie da się cofnąć.`,
    dismissConfirmLabel: 'Wpisz',
    dismissConfirmSuffix: ', żeby potwierdzić',
    dismissConfirm: 'Odpraw',
    dismissConfirmSub: (list: string) => `Usuwa ${list}`,
    dismissKeep: 'Zostaw w drużynie',

    orphanTitle: (pod: string) => `Wskrzesić ${pod}?`,
    orphanText:
      'Ten pod nie ma właściciela (Deploymentu, StatefulSetu ani innego kontrolera), więc nikt go nie odtworzy. Po wskrzeszeniu zniknie na stałe.',
    orphanConfirm: 'Wskrześ mimo to',
    orphanConfirmSub: (pod: string) => `Usuwa pod ${pod}`,
    orphanKeep: 'Zostaw',

    // Results in the message window: the same action name from button to result.
    reviving: (pod: string) => `Wskrzeszam ${pod}. Pod uruchamia się od nowa.`,
    revived: (pod: string) => `${pod} wskrzeszony.`,
    revivedHealthy: (app: string) => ` ${app} znów w pełni sił.`,
    orphanRevived: (pod: string) => `${pod} wskrzeszony i usunięty. Nie miał właściciela, więc nie wróci.`,
    restarting: (app: string) => `${app} odnawia siły. Wszystkie pody uruchamiają się od nowa, po kolei.`,
    restarted: (app: string) => `${app} odnowił siły. Wszystkie pody działają.`,
    dismissing: (app: string) => `Odprawiam ${app}.`,
    renewing: (host: string) => `Odnawiam ochronę ${host}. cert-manager wystawia nowy certyfikat.`,
    renewed: (host: string, date: string) => `Ochrona ${host} odnowiona do ${date}.`,
    dismissed: (app: string, list: string) => `${app} opuścił drużynę. Usunięto ${list}. Dane na dyskach zostały.`,

    /** "Nie udało się <verb>: <reason>" */
    failed: (verb: string, reason: string) => `Nie udało się ${verb}: ${reason}`,
    verb: {
      revive: (pod: string) => `wskrzesić ${pod}`,
      restart: (app: string) => `odnowić sił ${app}`,
      dismiss: (app: string) => `odprawić ${app}`,
      renew: (host: string) => `odnowić ochrony ${host}`,
    },
    partial: {
      restart: (list: string) => ` Odnowiono już: ${list}.`,
      dismiss: (list: string) => ` Usunięto już: ${list}.`,
    },
    reasons: {
      forbiddenPod: (ns: string) => `brak uprawnień do usuwania podów w namespace ${ns}. Sprawdź RBAC panelu.`,
      forbiddenRestart: (ns: string) => `brak uprawnień do zmiany workloadów w namespace ${ns}. Sprawdź RBAC panelu.`,
      forbiddenDismiss: (ns: string) => `brak uprawnień do usuwania workloadów w namespace ${ns}. Sprawdź RBAC panelu.`,
      forbiddenRenew: (ns: string) => `brak uprawnień do certificates/status w namespace ${ns}. Sprawdź RBAC panelu.`,
      certGone: 'tego certyfikatu nie ma w klastrze albo nie ma cert-managera.',
      certConflict: 'cert-manager właśnie zmienił ten certyfikat. Spróbuj jeszcze raz.',
      podGone: 'tego poda już nie ma w klastrze.',
      appGone: 'ta postać nie ma już workloadów w klastrze.',
      conflict: 'w międzyczasie pod został zastąpiony nowym. Sprawdź oddział jeszcze raz.',
      noRestartable: 'nie ma Deploymentów, StatefulSetów ani DaemonSetów do restartu.',
      noWorkloads: 'nie ma workloadów do usunięcia.',
      confirmMismatch: (ns: string) => `wpisana nazwa nie zgadza się z namespace ${ns}.`,
      orphan: 'pod nie ma właściciela, a usunięcie nie zostało potwierdzone.',
      notReady: 'panel wciąż łączy się z klastrem. Spróbuj za chwilę.',
      badOrigin: 'panel odrzucił żądanie z innej strony (nagłówek Origin). Otwórz panel pod jego własnym adresem.',
      network: 'brak połączenia z panelem. Sprawdź, czy działa, i spróbuj jeszcze raz.',
      unavailable: 'API klastra nie odpowiada. Spróbuj za chwilę.',
    },
  },

  hero: {
    back: 'Wróć do drużyny',
    visit: (host: string) => `Odwiedź ${host}`,
    level: (level: string) => `Poziom ${level}`,
    promoted: (when: string) => `ostatni awans ${when}`,
    namespace: 'Namespace',
    stats: { hp: 'HP', cpu: 'Procesor', memory: 'Pamięć' },
    hpText: (ready: number, total: number, podGenitive: string) => `${ready} z ${total} ${podGenitive} działa`,
    noData: 'brak danych',
    noMetricsHint: 'Klaster nie ma metrics-servera; po jego instalacji pojawi się tu zużycie procesora i pamięci.',
    /** Appended when the bar compares with requests because limits are missing. */
    requestSuffix: ' (request)',

    squad: 'Oddział',
    squadHint: 'Pody tej aplikacji. Kliknij poda, żeby zobaczyć jego dziennik.',
    squadEmpty: 'Oddział jest pusty: żaden pod nie działa.',
    restarts: (n: number) => `Restarty ${n}`,
    running: (since: string) => `działa ${since}`,
    node: (name: string) => `węzeł ${name}`,

    equipment: 'Ekwipunek',
    image: 'Obraz',
    disk: 'Dysk',
    address: 'Adres',
    secrets: 'Sekrety',
    secretsCount: (n: number) => `${n}, bez podglądu wartości`,
    none: 'brak',

    log: 'Dziennik poda',
    container: 'Kontener',
    previousRun: 'Poprzednie uruchomienie, zanim kontener padł',
    currentRun: 'Bieżące uruchomienie',
    logLoading: 'Wczytuję dziennik…',
    logEmpty: 'Dziennik jest pusty.',
    logEnded: 'Koniec dziennika.',
    logErrors: {
      not_found: 'Tego poda albo kontenera już nie ma.',
      forbidden: 'Brak uprawnień do czytania dziennika (pods/log). Sprawdź RBAC panelu.',
      waiting: 'Kontener jeszcze nie wystartował, więc nie ma dziennika.',
      no_previous: 'Nie ma poprzedniego uruchomienia do pokazania.',
      unavailable: 'Nie udało się pobrać dziennika. Wybierz poda jeszcze raz, żeby spróbować ponownie.',
    } as Record<string, string>,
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
    // Phone: the buttons under the message offer the next step.
    crashLoopShort: (pod: string, app: string) => `${pod} w ${app} padł i wstaje coraz wolniej (CrashLoopBackOff).`,
    failedShort: (pod: string, app: string, reason: string) => `${pod} w ${app} padł (${reason}).`,
    rising: (pod: string, app: string) => `${pod} w ${app} wciąż wstaje. Jeśli to potrwa, wskrześ go.`,
    noRoom: (pod: string, app: string) => `${pod} w ${app} czeka na miejsce w obozie (Unschedulable).`,
    system: (pod: string, reason: string) => `Kłopot na Zapleczu: ${pod} (${reason}). Szczegóły w Obozie.`,
    heroHealthy: (app: string) => `${app} jest w pełni sił.`,
    heroTrouble: (app: string, effect: string) => `${app} ma kłopot: ${effect}.`,
    heroMissing: 'Nie ma takiej postaci w drużynie. Mogła opuścić klaster.',
    campOne: (node: string, since: string) => `${node} pracuje ${since}.`,
    campStats: (cpu: number, memory: number) => ` Procesor ${cpu}%, pamięć ${memory}%.`,
    campFree: ' Obok czeka miejsce na kolejny węzeł.',
    campAll: (nodes: string) => `${nodes}, wszystkie gotowe.`,
    campDown: (node: string, since: string) => `${node} nie odpowiada ${since}. Pody z tego węzła mogą nie działać.`,
    mapExpiring: (host: string, days: string) =>
      `Ochrona ${host} wygasa za ${days}. Odnów ją, zanim przeglądarka zacznie ostrzegać.`,
    mapExpired: (host: string) => `Ochrona ${host} wygasła. Przeglądarka ostrzega przed tym adresem; odnów ją.`,
    mapFailing: (host: string, reason: string) =>
      `Ochrona ${host} nie działa (${reason}). Sprawdź cert-managera albo odnów ją.`,
    mapAllValid: 'Wszystkie certyfikaty są ważne.',
    mapNoCerts: 'Mapa pokazuje adresy aplikacji. Ochrona pojawi się, gdy w klastrze będzie cert-manager.',
    mapEmpty: 'Na mapie nie ma jeszcze żadnych lokacji.',
    log: 'Dziennik pokazuje ostatnie zdarzenia z klastra i akcje z panelu, od najnowszych.',
  },
} as const;
