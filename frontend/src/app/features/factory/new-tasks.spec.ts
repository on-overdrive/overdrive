import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { Entry, Owner, type Stage, type Workflow } from '@backend/features/workflows';
import type { TrackerIssueSummary } from '@core/integrations/issue-trackers-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AUTOMATIC_PROJECT, SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import { ISSUE_TASKS } from './issue-tasks';
import { NewTasks } from './new-tasks';

describe('NewTasks', () => {
  const store = {
    workflow: signal({ id: 'simple' } as Workflow),
  };
  const openNewTask = vi.fn();
  const startIssue = vi.fn();
  const visible = signal([{ id: 'web' }]);
  const review = { id: 'review' } as Stage;
  let newTasks: NewTasks;

  beforeEach(() => {
    vi.clearAllMocks();
    visible.set([{ id: 'web' }, { id: 'api' }]);
    store.workflow.set({ id: 'simple' } as Workflow);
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

  it('opens the form for the stage chosen, with its agent', () => {
    const agent = { providerIdentifier: 'codex', model: '', effort: 'high', mode: '' };
    const build = { id: 'build', owner: Owner.OwnerAgent, agent } as Stage;
    newTasks.start('web', build);
    expect(openNewTask).toHaveBeenCalledWith('web', agent, {
      workflowId: 'simple',
      stageId: 'build',
    });
  });

  it('starts in the stage of the new tasks of the workflow on screen', () => {
    const build = { id: 'build', owner: Owner.OwnerHuman, entry: Entry.EntryCreated } as Stage;
    store.workflow.set({ id: 'bugs', stages: [review, build] } as Workflow);
    newTasks.start('web');
    expect(openNewTask).toHaveBeenCalledWith('web', undefined, {
      workflowId: 'bugs',
      stageId: 'build',
    });
  });

  it('has the agent choose the project when there are several', () => {
    const place = { workflowId: 'simple', stageId: 'review' };
    newTasks.startAnywhere(review);
    expect(openNewTask).toHaveBeenLastCalledWith(AUTOMATIC_PROJECT, undefined, place);
    visible.set([{ id: 'web' }]);
    newTasks.startAnywhere(review);
    expect(openNewTask).toHaveBeenLastCalledWith('web', undefined, place);
  });

  it('starts an issue in the stage the input leads to, with its agent', async () => {
    const project = { id: 'web' } as Project;
    const issue = { key: 'WEB-7' } as TrackerIssueSummary;
    const agent = { providerIdentifier: 'codex', model: '', effort: '', mode: '' };
    const build = { id: 'build', owner: Owner.OwnerAgent, entry: Entry.EntryCreated, agent };
    store.workflow.set({ id: 'simple', stages: [review, build] } as Workflow);
    startIssue.mockResolvedValue(true);
    expect(await newTasks.startIssue(project, issue)).toBe(true);
    expect(startIssue).toHaveBeenCalledExactlyOnceWith(project, issue, agent, {
      workflowId: 'simple',
      stageId: 'build',
    });
    startIssue.mockRejectedValue(new Error('offline'));
    expect(await newTasks.startIssue(project, issue)).toBe(false);
  });
});
