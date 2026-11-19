import { useState } from 'react';
import type { LogEntry, Snapshot } from '../api/types';
import { Portrait } from '../components/Portrait';
import { formatLogTime } from '../text/format';
import { logLine } from '../text/log';
import { ui } from '../text/pl';

interface LogScreenProps {
  snapshot: Snapshot | undefined;
  now: Date;
}

type Filter = 'all' | 'trouble';

/** The camp's portrait color: the last of the eight (DESIGN.md). */
const CAMP_COLOR_INDEX = 7;

const isTrouble = (e: LogEntry) => e.severity === 'failed' || e.severity === 'pending';

/** Dziennik: cluster events and panel actions, newest first. */
export function LogScreen({ snapshot, now }: LogScreenProps) {
  const [filter, setFilter] = useState<Filter>('all');
  const entries = snapshot ? (filter === 'trouble' ? snapshot.log.filter(isTrouble) : snapshot.log) : [];

  const tabs: [Filter, string][] = [
    ['all', ui.log.all],
    ['trouble', ui.log.trouble],
  ];

  return (
    <>
      <div className="screen__head">
        <h1 className="screen__title">{ui.screens.log}</h1>
        <div className="picker" role="group" aria-label={ui.log.filter}>
          {tabs.map(([value, label]) => (
            <button key={value} type="button" className="pbtn" aria-pressed={filter === value} onClick={() => setFilter(value)}>
              {label}
            </button>
          ))}
        </div>
      </div>
      {snapshot && entries.length === 0 && (
        <p className="section-hint">{filter === 'trouble' ? ui.log.emptyTrouble : ui.log.empty}</p>
      )}
      <ol className="log-list">
        {entries.map((e, i) => {
          const { text, detail } = logLine(e);
          return (
            <li key={`${e.at}-${e.object}-${i}`} className="row log-entry">
              <span className="log-entry__time">{formatLogTime(new Date(e.at), now)}</span>
              {e.appId ? (
                <Portrait name={e.appName} initials={e.initials} colorIndex={e.colorIndex} size="log" />
              ) : (
                <Portrait name="" initials={ui.log.camp} colorIndex={CAMP_COLOR_INDEX} size="log" />
              )}
              <span className="log-entry__body">
                <span className={`log-entry__text log-entry__text--${e.severity}`}>{text}</span>
                {detail && <span className="mono log-entry__detail">{detail}</span>}
              </span>
            </li>
          );
        })}
      </ol>
    </>
  );
}
