/**
 * Log lines that look like errors are drawn in the danger color. This is a
 * readability hint only; it never changes HP or effects.
 */
const ERROR_WORDS = /\b(error|err|panic|fatal|exception|traceback|failed|failure)\b|level=(error|fatal)|"level":"(error|fatal)"/i;

export function isErrorLine(text: string): boolean {
  return ERROR_WORDS.test(text);
}
