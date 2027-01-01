import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import {
  IssueTrackersStore,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectChooser } from './project-chooser';
import { IssueTaskStarter } from './issue-task-starter';

const project = { id: 'web', name: 'web', path: '/web', baseBranch: 'main' } as Project;
const issue = { key: 'WEB-7', summary: 'Fix the login' } as TrackerIssueSummary;

describe('IssueTaskStarter', () => {
  const create = vi.fn(() => Promise.resolve());
  const read = vi.fn();
  const ask = vi.fn();
  const choose = vi.fn();
  let starter: IssueTaskStarter;

  beforeEach(() => {
    vi.clearAllMocks();
    // Other tests leave the branch they chose for the same project.
    localStorage.clear();
    read.mockResolvedValue({ ...issue, brief: 'The brief', assignee: 'Ada', assignedToMe: true });
    const branches = [{ name: 'main' }, { name: 'develop' }];
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () => Response.json(branches));
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { create } },
        { provide: ProjectChooser, useValue: { choose } },
        { provide: ConfirmationStore, useValue: { ask } },
        { provide: IssueTrackersStore, useValue: { issue: read } },
        {
          provide: AgentsStore,
          useValue: {
            defaultProvider: () => 'claude-code',
            usable: signal([
              { identifier: 'claude-code', supportsPrompt: true },
              { identifier: 'codex', supportsPrompt: false },
            ]),
          },
        },
        {
          provide: ContextProfilesStore,
          useValue: { profiles: signal([]), defaultIdentifier: signal('removed') },
        },
      ],
    });
    starter = TestBed.inject(IssueTaskStarter);
  });

  afterEach(() => vi.restoreAllMocks());

  it('creates the task the dialog would, with the issue for its agent', async () => {
    expect(await starter.start(project, issue)).toBe(true);
    expect(create).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({
        projectId: 'web',
        title: 'WEB-7 Fix the login',
        prompt: 'WEB-7 Fix the login',
        providerIdentifier: 'claude-code',
        contextProfileIdentifier: '',
        startPoint: { kind: 'revision', value: 'develop' },
        branchName: 'WEB-7-fix-the-login',
        issueDescription: 'The brief',
      }),
    );
  });

  it('runs the agent of the stage, as it was chosen', async () => {
    const chosen = { model: 'large', effort: 'high', mode: 'plan' };
    const factoryStage = { workflowId: 'simple', stageId: 'build' };
    await starter.start(project, issue, { providerIdentifier: 'codex', ...chosen }, factoryStage);
    expect(create).toHaveBeenLastCalledWith(
      expect.objectContaining({ providerIdentifier: 'codex', prompt: '', ...chosen, factoryStage }),
    );
    await starter.start(project, issue, { providerIdentifier: 'removed', ...chosen });
    expect(create).toHaveBeenLastCalledWith(
      expect.objectContaining({ providerIdentifier: 'claude-code', model: undefined }),
    );
  });

  it('has the agent choose the project from the issue when none is given', async () => {
    choose.mockResolvedValue({ ...project, id: 'api' });
    await starter.start(undefined, issue);
    expect(choose).toHaveBeenCalledExactlyOnceWith('WEB-7 Fix the login\n\nThe brief');
    expect(create).toHaveBeenCalledWith(expect.objectContaining({ projectId: 'api' }));
  });

  it('asks before it takes the issue of someone else', async () => {
    read.mockResolvedValue({ ...issue, assignee: 'Grace', assignedToMe: false });
    ask.mockResolvedValue(false);
    expect(await starter.start(project, issue)).toBe(false);
    expect(create).not.toHaveBeenCalled();
  });

  it('starts even when the tracker cannot be read', async () => {
    read.mockRejectedValue(new Error('offline'));
    expect(await starter.start(project, issue)).toBe(true);
    expect(create).toHaveBeenCalledWith(expect.objectContaining({ issueDescription: '' }));
  });
});
