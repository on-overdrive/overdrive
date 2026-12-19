import { describe, expect, it } from 'vitest';
import {
  checkedJustNow,
  formatKeyValues,
  isComplete,
  nameProblem,
  joinCommandLine,
  parseKeyValues,
  splitCommandLine,
} from './server-text';

describe('splitCommandLine', () => {
  it.each([
    ['npx -y @scope/server', ['npx', '-y', '@scope/server']],
    ['node "my server.js" --flag', ['node', 'my server.js', '--flag']],
    ["  uvx   tool  ''", ['uvx', 'tool', '']],
    ['', []],
  ])('splits %j', (line, words) => {
    expect(splitCommandLine(line)).toEqual(words);
  });

  it('is undone by joinCommandLine', () => {
    const words = ['node', 'my server.js', '--flag'];
    expect(splitCommandLine(joinCommandLine(words[0], words.slice(1)))).toEqual(words);
  });
});

describe('key values', () => {
  it('reads one pair per line and leaves out the lines without a name', () => {
    expect(parseKeyValues('TOKEN=a=b\n=x\nplain\n KEY = v ', '=')).toEqual({
      TOKEN: 'a=b',
      KEY: 'v',
    });
  });

  it('writes what it reads', () => {
    const headers = { Authorization: 'Bearer x' };
    expect(parseKeyValues(formatKeyValues(headers, ':'), ':')).toEqual(headers);
  });
});

describe('isComplete', () => {
  const base = { name: 'n', command: '', arguments: [], environment: {}, url: '', headers: {} };
  it('wants a command for a local server and an address for an HTTP one', () => {
    expect(isComplete({ ...base, transport: 'stdio', command: 'npx' })).toBe(true);
    expect(isComplete({ ...base, transport: 'stdio' })).toBe(false);
    expect(isComplete({ ...base, transport: 'http', url: 'https://x.dev/mcp' })).toBe(true);
    expect(isComplete({ ...base, transport: 'http', url: 'x.dev' })).toBe(false);
    expect(isComplete({ ...base, name: ' ', transport: 'stdio', command: 'npx' })).toBe(false);
  });
});

describe('checkedJustNow', () => {
  it('holds for under a minute', () => {
    const now = Date.parse('2026-01-01T00:01:00Z');
    expect(checkedJustNow('2026-01-01T00:00:30Z', now)).toBe(true);
    expect(checkedJustNow('2026-01-01T00:00:00Z', now)).toBe(false);
  });
});

describe('nameProblem', () => {
  it.each([
    ['github', undefined],
    ['my-server_2', undefined],
    ['', undefined],
    ['my server', 'invalid'],
    ['é', 'invalid'],
    ['Overdrive', 'reserved'],
  ])('judges %j', (name, problem) => {
    expect(nameProblem(name)).toBe(problem);
  });
});
