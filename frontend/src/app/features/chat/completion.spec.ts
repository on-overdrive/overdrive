import { describe, expect, it } from 'vitest';
import type { Command } from '@backend/features/conversations';
import {
  baseName,
  findTrigger,
  folderOf,
  opensInTerminal,
  outsideQuery,
  rankCommands,
  rankEntries,
  rankFiles,
} from './completion';

describe('findTrigger', () => {
  it('completes a command only at the start of the message', () => {
    expect(findTrigger('/comp', 5)).toEqual({ kind: 'command', query: 'comp', start: 0 });
    expect(findTrigger('/', 1)).toEqual({ kind: 'command', query: '', start: 0 });
    expect(findTrigger('/compact now', 12)).toBeUndefined();
    expect(findTrigger('see /comp', 9)).toBeUndefined();
  });

  it('completes a file after an @ that starts a word', () => {
    expect(findTrigger('read @src/ap', 12)).toEqual({ kind: 'file', query: 'src/ap', start: 5 });
    expect(findTrigger('@', 1)).toEqual({ kind: 'file', query: '', start: 0 });
    expect(findTrigger('mail me@home', 12)).toBeUndefined();
    expect(findTrigger('read @src now', 13)).toBeUndefined();
  });

  it('reads only the text before the cursor', () => {
    expect(findTrigger('read @src and more', 9)).toEqual({ kind: 'file', query: 'src', start: 5 });
  });
});

describe('rankFiles', () => {
  const files = [
    'README.md',
    'src/',
    'src/app/',
    'src/app/chat-view.ts',
    'src/app/layout.ts',
    'src/main.ts',
    'docs/chat.md',
  ];

  it('shows the top of the worktree without a query', () => {
    expect(rankFiles(files, '', 10)).toEqual(['README.md', 'src/']);
  });

  it('prefers names starting with the query, then paths holding it', () => {
    expect(rankFiles(files, 'chat', 10)).toEqual(['docs/chat.md', 'src/app/chat-view.ts']);
    expect(rankFiles(files, 'src/app/', 2)).toEqual(['src/app/', 'src/app/layout.ts']);
    expect(rankFiles(files, 'cv', 10)).toEqual(['src/app/chat-view.ts']);
    expect(rankFiles(files, 'MAIN', 10)).toEqual(['src/main.ts']);
  });
});

describe('rankCommands', () => {
  const command = (name: string, description = ''): Command => ({
    name,
    description,
    source: 'builtin',
    argument: '',
  });
  const commands = [
    command('clear'),
    command('compact', 'Summarize the conversation'),
    command('frontend:review'),
    command('review'),
  ];

  it('puts the names that start with the query first, then the others', () => {
    expect(rankCommands(commands, 'rev', 10).map((found) => found.name)).toEqual([
      'review',
      'frontend:review',
    ]);
    expect(rankCommands(commands, 'summ', 10).map((found) => found.name)).toEqual(['compact']);
  });

  it('keeps first a name that starts with the query over an earlier one whose description holds it', () => {
    const listed = [command('add-dir', 'Add a directory to resume from'), command('resume')];

    expect(rankCommands(listed, 're', 1).map((found) => found.name)).toEqual(['resume']);
  });

  it('lists the commands in alphabetical order when nothing is typed, up to the limit', () => {
    expect(rankCommands(commands, '', 3).map((found) => found.name)).toEqual([
      'clear',
      'compact',
      'frontend:review',
    ]);
  });
});

describe('paths', () => {
  it('splits a path into its folder and its name', () => {
    expect(baseName('src/app/main.ts')).toBe('main.ts');
    expect(baseName('src/app/')).toBe('app/');
    expect(folderOf('src/app/main.ts')).toBe('src/app/');
    expect(folderOf('src/')).toBe('');
  });
});

describe('opensInTerminal', () => {
  const commands: Command[] = [
    { name: 'resume', description: '', source: 'builtin', argument: '', interactive: true },
    { name: 'model', description: '', source: 'builtin', argument: 'model', interactive: true },
    { name: 'compact', description: '', source: 'builtin', argument: '' },
  ];

  it('sends an interactive command without argument to the terminal', () => {
    expect(opensInTerminal('/resume', commands)).toBe(true);
    expect(opensInTerminal(' /model ', commands)).toBe(true);
  });

  it('leaves a command with an argument, another command and a message in the chat', () => {
    expect(opensInTerminal('/model opus', commands)).toBe(false);
    expect(opensInTerminal('/compact', commands)).toBe(false);
    expect(opensInTerminal('resume', commands)).toBe(false);
  });
});

describe('outsideQuery', () => {
  it('splits a query that leaves the worktree into its folder and name', () => {
    expect(outsideQuery('..')).toEqual({ folder: '', name: '..' });
    expect(outsideQuery('../')).toEqual({ folder: '../', name: '' });
    expect(outsideQuery('../../sha')).toEqual({ folder: '../../', name: 'sha' });
    expect(outsideQuery('~/Doc')).toEqual({ folder: '~/', name: 'Doc' });
    expect(outsideQuery('/Users/me/')).toEqual({ folder: '/Users/me/', name: '' });
    expect(outsideQuery('C:\\Users\\me')).toEqual({ folder: 'C:/Users/', name: 'me' });
  });

  it('leaves the queries inside the worktree alone', () => {
    expect(outsideQuery('src/app')).toBeUndefined();
    expect(outsideQuery('.github/')).toBeUndefined();
    expect(outsideQuery('')).toBeUndefined();
  });
});

describe('rankEntries', () => {
  const entries = ['.git/', 'notes.md', 'project/', 'shared/', 'my-project.txt'];

  it('offers the folder above first, and hides hidden entries', () => {
    expect(rankEntries(entries, '', 10)).toEqual([
      '../',
      'notes.md',
      'project/',
      'shared/',
      'my-project.txt',
    ]);
    expect(rankEntries(entries, '..', 10)).toEqual(['../']);
    expect(rankEntries(entries, '.g', 10)).toEqual(['.git/']);
  });

  it('puts the entries that start with the name first', () => {
    expect(rankEntries(entries, 'proj', 10)).toEqual(['project/', 'my-project.txt']);
  });
});
