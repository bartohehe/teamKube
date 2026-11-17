import { useLayoutEffect, useRef } from 'react';
import { usePodLog } from '../api/podLog';
import { isErrorLine } from '../lib/logs';
import { formatClock } from '../text/format';
import { ui } from '../text/pl';

/** How close to the bottom (px) still counts as "following" the log. */
const STICK_PX = 24;

/**
 * One container log in a scrolling box. It follows new lines while the
 * user is at the bottom and stays put when they scroll up to read.
 */
export function LogView({ url, label }: { url: string; label: string }) {
  const { lines, status, error } = usePodLog(url);
  const box = useRef<HTMLPreElement>(null);
  const atBottom = useRef(true);

  useLayoutEffect(() => {
    const el = box.current;
    if (el && atBottom.current) el.scrollTop = el.scrollHeight;
  }, [lines]);

  const onScroll = () => {
    const el = box.current;
    if (el) atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < STICK_PX;
  };

  let note: string | null = null;
  if (status === 'loading') note = ui.hero.logLoading;
  else if (status === 'failed') note = (error && ui.hero.logErrors[error]) ?? ui.hero.logErrors.unavailable ?? null;
  else if (lines.length === 0) note = ui.hero.logEmpty;
  else if (status === 'ended') note = ui.hero.logEnded;

  return (
    // tabIndex makes the scrolling box reachable with the keyboard.
    <pre ref={box} className="log" onScroll={onScroll} tabIndex={0} aria-label={label}>
      {lines.map((l, i) => (
        <span key={i} className={isErrorLine(l.text) ? 'log__line log__line--error' : 'log__line'}>
          {l.time && <span className="log__time">{formatClock(new Date(l.time))} </span>}
          {l.text}
          {'\n'}
        </span>
      ))}
      {note && <span className="log__note">{note}</span>}
    </pre>
  );
}
