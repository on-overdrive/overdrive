import { describe, expect, it } from 'vitest';
import type { FactoryTask } from './factory-task';
import { matchingMentions, mentionedTasks, mentionsOf, withoutMentions } from './task-mentions';

const entry = (id: string, title: string) => ({ task: { id, title } }) as FactoryTask;
const theme = entry('1111-a', 'Thème clair');
const first = entry('2222-b', 'Fix the login');
const second = entry('3333-c', 'Fix the login');
const mentions = mentionsOf([theme, first, second]);

describe('the mentions of tasks', () => {
  it('name each task apart', () => {
    expect([...mentions.keys()]).toEqual([
      'theme-clair',
      'fix-the-login-2222',
      'fix-the-login-3333',
    ]);
  });

  it('match those that start like the query first, accents or not', () => {
    const names = (query: string) => matchingMentions(mentions, query, 2).map(([name]) => name);
    expect(names('THÈ')).toEqual(['theme-clair', 'fix-the-login-2222']);
    expect(names('clair')).toEqual(['theme-clair']);
  });

  it('tell who a message is for, each once', () => {
    const text = '@theme-clair, wait for @fix-the-login-3333 then @theme-clair @src/main.go';
    expect(mentionedTasks(text, mentions)).toEqual([theme, second]);
    expect(mentionedTasks('fix @the', mentions)).toEqual([]);
  });

  it('leave the message, with titles in place of names', () => {
    expect(withoutMentions('@theme-clair @fix-the-login-2222 rebase', mentions)).toBe('rebase');
    expect(withoutMentions('wait for @theme-clair, and read @src/main.go', mentions)).toBe(
      'wait for “Thème clair”, and read @src/main.go',
    );
  });
});
