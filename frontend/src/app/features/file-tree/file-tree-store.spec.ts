import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { FileTreeStore, worktreeFiles } from './file-tree-store';

const change = (path: string, status: FileChangeStatus, previousPath = ''): FileChange => ({
  path,
  previousPath,
  status,
  binary: false,
  additions: 0,
  deletions: 0,
  hunks: null,
});

describe('worktreeFiles', () => {
  it('leaves the folders of the list out', () => {
    expect(worktreeFiles(['src/', 'src/main.go'], [])).toEqual([{ path: 'src/main.go' }]);
  });

  it('adds a created file the list does not hold yet, and marks a modified one', () => {
    const created = change('new.go', FileChangeStatus.FileChangeStatusUntracked);
    const modified = change('main.go', FileChangeStatus.FileChangeStatusModified);
    expect(worktreeFiles(['main.go'], [created, modified])).toEqual([
      { path: 'main.go', change: modified },
      { path: 'new.go', change: created },
    ]);
  });

  it('leaves out a deleted file and the previous path of a renamed one', () => {
    const deleted = change('gone.go', FileChangeStatus.FileChangeStatusDeleted);
    const renamed = change('after.go', FileChangeStatus.FileChangeStatusRenamed, 'before.go');
    expect(worktreeFiles(['before.go', 'gone.go'], [deleted, renamed])).toEqual([
      { path: 'after.go', change: renamed },
    ]);
  });
});

describe('FileTreeStore', () => {
  const againstBase = signal<FileChange[]>([]);
  let answers: Record<string, Promise<string[]>>;
  let store: FileTreeStore;

  beforeEach(() => {
    againstBase.set([]);
    answers = { task: Promise.resolve(['README.md', 'src/', 'src/app/', 'src/app/main.go']) };
    vi.stubGlobal('_wails', {});
    setTransport({
      call: (_objectID, _method, _windowName, request) => answers[request.args[0]],
    });
    TestBed.configureTestingModule({
      providers: [{ provide: WorktreeChangesStore, useValue: { againstBase } }],
    });
    store = TestBed.inject(FileTreeStore);
  });

  afterEach(() => setTransport(null));

  const shown = () =>
    store.rows().map((row) => (row.kind === 'folder' ? `${row.name}/` : row.item.path));

  it('starts with its folders closed, and opens the one toggled', async () => {
    await store.load('task');
    expect(shown()).toEqual(['src/app/', 'README.md']);

    store.toggleFolder('src/app');
    expect(shown()).toEqual(['src/app/', 'src/app/main.go', 'README.md']);

    store.toggleFolder('src/app');
    expect(shown()).toEqual(['src/app/', 'README.md']);
  });

  it('shows the files matching the filter, whatever their case, in open folders', async () => {
    await store.load('task');
    store.filter.set(' MAIN ');
    expect(shown()).toEqual(['src/app/', 'src/app/main.go']);
    expect(store.truncated()).toBe(false);
  });

  it('cuts a filter matching too many files, and says so', async () => {
    answers['task'] = Promise.resolve(Array.from({ length: 201 }, (_, index) => `${index}.go`));
    await store.load('task');
    expect(store.rows()).toHaveLength(201);
    store.filter.set('go');
    expect(store.rows()).toHaveLength(200);
    expect(store.truncated()).toBe(true);
  });

  it('keeps the open folders when the same task loads again, not for another', async () => {
    answers['other'] = answers['task'];
    await store.load('task');
    store.toggleFolder('src/app');
    store.filter.set('main');
    await store.load('task');
    expect(store.openFolders().has('src/app')).toBe(true);

    await store.load('other');
    expect(store.openFolders().size).toBe(0);
    expect(store.filter()).toBe('');
  });

  it('ignores the late answer of the previous task', async () => {
    let answerLate: (files: string[]) => void = () => undefined;
    answers['slow'] = new Promise((resolve) => (answerLate = resolve));
    const slow = store.load('slow');
    await store.load('task');
    answerLate(['late.go']);
    await slow;
    expect(shown()).toEqual(['src/app/', 'README.md']);
  });

  it('tells why the files could not be listed', async () => {
    answers['task'] = Promise.reject(new Error('git failed'));
    await store.load('task');
    expect(store.error()).toContain('git failed');
  });
});
