/**
 * Portrait colours. DESIGN.md defines eight portrait colours as tokens
 * --color-portrait-1 … --color-portrait-8. The backend passes an explicit
 * palette index when the `druzyna/color` annotation names one of them;
 * otherwise the colour is derived from the character's name here.
 */

export const PORTRAIT_COUNT = 8;

/**
 * Deterministic palette index (0–7) for a name.
 *
 * FNV-1a is a tiny, well-spread hash; Math.imul keeps the multiplication in
 * 32-bit integer space, and `>>> 0` turns the result back into an unsigned
 * number before the modulo.
 */
export function portraitIndex(name: string): number {
  let hash = 0x811c9dc5;
  for (let i = 0; i < name.length; i++) {
    hash ^= name.charCodeAt(i);
    hash = Math.imul(hash, 0x01000193) >>> 0;
  }
  return hash % PORTRAIT_COUNT;
}

/** CSS value for a palette index, e.g. "var(--color-portrait-3)". */
export function portraitColor(index: number): string {
  return `var(--color-portrait-${index + 1})`;
}

/** CSS colour for a character: explicit index if given, else from the name. */
export function portraitColorFor(name: string, index?: number | null): string {
  const valid = index != null && Number.isInteger(index) && index >= 0 && index < PORTRAIT_COUNT;
  return portraitColor(valid ? index : portraitIndex(name));
}
