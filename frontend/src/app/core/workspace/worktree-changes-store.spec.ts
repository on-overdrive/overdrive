import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';
import { WorktreeChangesStore } from './worktree-changes-store';

function createStore(selectedTask = signal({ id: 'first', projectId: 'project' })) {
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [
      { provide: TasksStore, useValue: { selectedTask } },
      { provide: ProjectsStore, useValue: { find: () => ({ baseBranch: 'main' }) } },
    ],
  });
  return TestBed.inject(WorktreeChangesStore);
}

describe('WorktreeChangesStore', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => localStorage.clear());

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

  it('keeps the choice of a task, until it goes back to the default', () => {
    createStore().chooseBaseBranch('develop');

    const reopened = createStore();
    expect(reopened.baseBranch()).toBe('develop');

    reopened.chooseBaseBranch('main');
    expect(createStore().baseBranch()).toBe('main');
  });
});
