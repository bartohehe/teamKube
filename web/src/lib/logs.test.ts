import { describe, expect, it } from 'vitest';
import { isErrorLine } from './logs';

describe('isErrorLine', () => {
  it.each([
    ['panic: anthropic: 401 authentication_error: invalid x-api-key', true],
    ['exit status 2 ERROR', true],
    ['time=21:52 level=error msg="db down"', true],
    ['{"level":"fatal","msg":"x"}', true],
    ['Traceback (most recent call last):', true],
    ['connection failed, retrying', true],
    ['GET /healthz 200 1ms', false],
    ['starting logiq-api on :8080', false],
    ['errors_total=0', false],
    ['terror', false],
  ])('%j -> %s', (line, want) => {
    expect(isErrorLine(line)).toBe(want);
  });
});
