import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { Entry, Owner, type Stage, type Workflow } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { NewTasks } from './new-tasks';

describe('NewTasks', () => {
  const store = {
    projectFilter: signal(''),
    workflow: signal({ id: 'simple' }),
    workflows: signal<Workflow[]>([]),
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
    store.workflows.set([]);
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
    expect(openNewTask).toHaveBeenCalledWith('web', undefined, undefined);
    newTasks.created(entry);
    newTasks.created(entry);
    expect(store.putIn).toHaveBeenCalledExactlyOnceWith(entry, 'simple', 'review');
    expect(store.showTask).toHaveBeenCalledExactlyOnceWith(entry);
  });

  it('offers the agent of the stage that takes the task, and records that it started so', () => {
    const fetch = vi.spyOn(globalThis, 'fetch').mockResolvedValue(Response.json(null));
    const agent = { providerIdentifier: 'codex', model: '', effort: 'high', mode: '' };
    const build = { owner: Owner.OwnerAgent, entry: Entry.EntryCreated, agent } as Stage;
    store.workflows.set([{ stages: [review, build] } as Workflow]);
    const created = (providerIdentifier: string) =>
      newTasks.created({ task: { id: 'task', providerIdentifier } } as FactoryTask);

    newTasks.start('web');
    expect(openNewTask).toHaveBeenCalledWith('web', agent, undefined);
    created('claude-code');
    expect(fetch).not.toHaveBeenCalled();
    newTasks.start('web');
    created('codex');
    expect(JSON.parse(String(fetch.mock.calls[0][1]?.body)).args.args).toEqual(['task', agent]);
    fetch.mockRestore();
  });

  it('offers the issues of a tracker, in the project chosen when there are several', () => {
    const event = { stopPropagation: vi.fn(), currentTarget: document.body };
    newTasks.startFrom(event as unknown as MouseEvent, undefined, 'linear');
    expect(openNewTask).not.toHaveBeenCalled();
    TestBed.inject(ContextMenuStore).menu()!.items[1].run!();
    expect(openNewTask).toHaveBeenLastCalledWith('api', undefined, 'linear');
    store.projectFilter.set('web');
    newTasks.startFrom(event as unknown as MouseEvent);
    expect(openNewTask).toHaveBeenLastCalledWith('web', undefined, undefined);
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
