import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Stage } from '@backend/features/workflows';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { NewTasks } from './new-tasks';

describe('NewTasks', () => {
  const store = {
    projectFilter: signal(''),
    workflow: signal({ id: 'simple' }),
    putIn: vi.fn(),
    showTask: vi.fn(),
  };
  const openNewTask = vi.fn();
  const entry = { task: { id: 'task' } } as FactoryTask;
  const review = { id: 'review' } as Stage;
  let newTasks: NewTasks;

  beforeEach(() => {
    vi.clearAllMocks();
    store.projectFilter.set('');
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: store },
        { provide: SelectionStore, useValue: { openNewTask } },
        { provide: ProjectsStore, useValue: { visible: signal([{ id: 'web' }, { id: 'api' }]) } },
      ],
    });
    newTasks = TestBed.inject(NewTasks);
  });

  it('puts the task in the stage it was created for, once', () => {
    newTasks.start('web', review);
    expect(openNewTask).toHaveBeenCalledWith('web');
    newTasks.created(entry);
    newTasks.created(entry);
    expect(store.putIn).toHaveBeenCalledExactlyOnceWith(entry, 'simple', 'review');
    expect(store.showTask).toHaveBeenCalledExactlyOnceWith(entry);
  });

  it('forgets the stage when the user gives up', () => {
    newTasks.start('web', review);
    newTasks.forget();
    newTasks.created(entry);
    expect(store.putIn).not.toHaveBeenCalled();
  });

  it('offers the project of the filter only', () => {
    expect(newTasks.projects()).toHaveLength(2);
    store.projectFilter.set('api');
    expect(newTasks.projects()).toEqual([{ id: 'api' }]);
  });
});
