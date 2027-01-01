import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';
import { WorktreeChangesStore } from './worktree-changes-store';

function createStore(
  selectedTask = signal<{ id: string; projectId: string; worktreePath?: string }>({
    id: 'first',
    projectId: 'project',
  }),
) {
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [
      { provide: TasksStore, useValue: { selectedTask } },
      { provide: ProjectsStore, useValue: { find: () => ({ baseBranch: 'main' }) } },
    ],
  });
  return TestBed.inject(WorktreeChangesStore);
}

/** The identifier of the method in the bindings. */
const HIDES_SUBMODULE_EDITS = 747302202;

describe('WorktreeChangesStore', () => {
  it('compares with the base branch of the project until another one is chosen', () => {
    const selectedTask = signal({ id: 'first', projectId: 'project' });
    const store = createStore(selectedTask);
    expect(store.baseBranch()).toBe('main');

    store.chooseBaseBranch('develop');
    expect(store.baseBranch()).toBe('develop');
    expect(store.defaultBaseBranch()).toBe('main');

    selectedTask.set({ id: 'second', projectId: 'project' });
    expect(store.baseBranch()).toBe('main');
  });

  it('goes back to the default', () => {
    const store = createStore();
    store.chooseBaseBranch('develop');
    store.chooseBaseBranch('main');
    expect(store.baseBranch()).toBe('main');
  });

  describe('in the application', () => {
    /** What the backend answers about the submodules, by worktree. */
    const hiding = new Map([['/sandboxed', true]]);

    beforeEach(() => {
      vi.stubGlobal('_wails', {});
      vi.spyOn(globalThis, 'fetch').mockImplementation((_, options) => {
        const { methodID, args } = JSON.parse(String(options?.body)).args as {
          methodID: number;
          args: [string];
        };
        return Promise.resolve(
          Response.json(methodID === HIDES_SUBMODULE_EDITS ? (hiding.get(args[0]) ?? false) : null),
        );
      });
    });
    afterEach(() => {
      vi.unstubAllGlobals();
      vi.restoreAllMocks();
    });

    it('tells when the edits inside the submodules are left out, for the task on screen', async () => {
      const selectedTask = signal({
        id: 'first',
        projectId: 'project',
        worktreePath: '/sandboxed',
      });
      const store = createStore(selectedTask);
      await store.refresh();
      expect(store.hidesSubmoduleEdits()).toBe(true);
      expect(store.error()).toBe('');

      selectedTask.set({ id: 'second', projectId: 'project', worktreePath: '/free' });
      await store.refresh();
      expect(store.hidesSubmoduleEdits()).toBe(false);
    });
  });
});
