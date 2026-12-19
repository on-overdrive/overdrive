import { describe, expect, it } from 'vitest';
import {
  givesServer,
  leftOutTools,
  withName,
  withServer,
  withTool,
  type BotServerChoice,
} from './bot-server-choices';

describe('the servers of a bot', () => {
  const choices: BotServerChoice[] = [{ serverId: 'github', leftOutTools: ['delete_repo'] }];

  it('gives a server and takes it back', () => {
    expect(givesServer(withServer([], 'docs', true), 'docs')).toBe(true);
    expect(withServer(choices, 'github', false)).toEqual([]);
  });

  it('keeps the left out tools of a server already given', () => {
    expect(withServer(choices, 'github', true)).toEqual(choices);
  });

  it('leaves a tool out and offers it again', () => {
    const left = withTool(choices, 'github', 'create_issue', false);
    expect(leftOutTools(left, 'github')).toEqual(['delete_repo', 'create_issue']);
    expect(leftOutTools(withTool(left, 'github', 'delete_repo', true), 'github')).toEqual([
      'create_issue',
    ]);
  });

  it('adds and removes a name once', () => {
    expect(withName(['a'], 'a', true)).toEqual(['a']);
    expect(withName(['a', 'b'], 'a', false)).toEqual(['b']);
  });
});
