import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { Entry, Owner, type Stage, type Workflow } from '@backend/features/workflows';
import type { TrackerIssueSummary } from '@core/integrations/issue-trackers-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { ISSUE_TASKS } from './issue-tasks';
import { NewTasks } from './new-tasks';

describe('NewTasks', () => {
  const store = {
    workflow: signal({ id: 'simple' } as Workflow),
    workflows: signal<Workflow[]>([]),
    putIn: vi.fn(),
    showTask: vi.fn(),
  };
  const openNewTask = vi.fn();
  const startIssue = vi.fn();
  const visible = signal([{ id: 'web' }]);
  const entry = { task: { id: 'task' } } as FactoryTask;
  const review = { id: 'review' } as Stage;
  let newTasks: NewTasks;

  beforeEach(() => {
    vi.clearAllMocks();
    visible.set([{ id: 'web' }, { id: 'api' }]);
    store.workflow.set({ id: 'simple' } as Workflow);
    store.workflows.set([]);
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: store },
        { provide: SelectionStore, useValue: { openNewTask } },
        { provide: ISSUE_TASKS, useValue: { start: startIssue } },
        { provide: ProjectsStore, useValue: { visible } },
      ],
    });
    newTasks = TestBed.inject(NewTasks);
  });

  it('puts the task in the stage it was created for, once', () => {
    newTasks.start('web', review);
    expect(openNewTask).toHaveBeenCalledWith('web', undefined);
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
    expect(openNewTask).toHaveBeenCalledWith('web', agent);
    created('claude-code');
    expect(fetch).not.toHaveBeenCalled();
    newTasks.start('web');
    created('codex');
    expect(JSON.parse(String(fetch.mock.calls[0][1]?.body)).args.args).toEqual(['task', agent]);
    fetch.mockRestore();
  });

  it('creates the task in the project chosen when there are several', () => {
    const event = { stopPropagation: vi.fn(), currentTarget: document.body };
    newTasks.startFrom(event as unknown as MouseEvent);
    expect(openNewTask).not.toHaveBeenCalled();
    TestBed.inject(ContextMenuStore).menu()!.items[1].run!();
    expect(openNewTask).toHaveBeenLastCalledWith('api', undefined);
    visible.set([{ id: 'web' }]);
    newTasks.startFrom(event as unknown as MouseEvent);
    expect(openNewTask).toHaveBeenLastCalledWith('web', undefined);
  });

  it('starts an issue in the stage the input leads to, with its agent', async () => {
    const project = { id: 'web' } as Project;
    const issue = { key: 'WEB-7' } as TrackerIssueSummary;
    const agent = { providerIdentifier: 'codex', model: '', effort: '', mode: '' };
    const build = { id: 'build', owner: Owner.OwnerAgent, entry: Entry.EntryCreated, agent };
    const shown = { id: 'simple', stages: [review, build] } as Workflow;
    store.workflow.set(shown);
    store.workflows.set([{ id: 'other' } as Workflow, shown]);
    startIssue.mockResolvedValue(true);
    expect(await newTasks.startIssue(project, issue)).toBe(true);
    expect(startIssue).toHaveBeenCalledExactlyOnceWith(project, issue, agent);
    newTasks.created(entry);
    expect(store.putIn).toHaveBeenCalledExactlyOnceWith(entry, 'simple', 'build');

    startIssue.mockResolvedValue(false);
    expect(await newTasks.startIssue(project, issue)).toBe(false);
    newTasks.created(entry);
    expect(store.putIn).toHaveBeenCalledOnce();
  });

  it('forgets the stage when the user gives up', () => {
    newTasks.start('web', review);
    newTasks.forget();
    newTasks.created(entry);
    expect(store.putIn).not.toHaveBeenCalled();
  });
});
