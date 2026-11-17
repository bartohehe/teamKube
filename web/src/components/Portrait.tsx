import { portraitColorFor } from '../lib/portrait';

interface PortraitProps {
  name: string;
  initials: string;
  colorIndex: number | null;
  size: 'list' | 'hero' | 'log' | 'phone';
}

/** Square portrait with initials. Decorative: the name is always next to it. */
export function Portrait({ name, initials, colorIndex, size }: PortraitProps) {
  return (
    <span
      className={`portrait portrait--${size}`}
      style={{ background: portraitColorFor(name, colorIndex) }}
      aria-hidden="true"
    >
      {initials}
    </span>
  );
}
