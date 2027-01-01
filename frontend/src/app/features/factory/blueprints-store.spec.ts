import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { ToastStore } from '@core/notifications/toast-store';
import { BlueprintsStore } from './blueprints-store';
import { FactoryStore } from './factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const URL = 'git@example.com:team/workflows.git';

function workflowWithMode(mode: string): Workflow {
  const workflow = workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text);
  const [first, ...others] = workflow.stages!;
  const agent = { providerIdentifier: 'claude-code', model: '', effort: '', mode };
  return { ...workflow, stages: [{ ...first, agent }, ...others] };
}

const CATALOGS = {
  'claude-code': {
    modes: [
      { identifier: 'plan', label: 'Plan' },
      { identifier: 'yolo', label: 'YOLO', dangerous: true },
    ],
  },
};

describe('BlueprintsStore', () => {
  const add = vi.fn();
  const ask = vi.fn();
  const askUrl = vi.fn();
  const showFailure = vi.fn();
  let store: BlueprintsStore;

  /** What the backend answers to the next calls, in order; an error fails one. */
  let answers: unknown[] = [];

  beforeEach(() => {
    vi.clearAllMocks();
    vi.stubGlobal('_wails', {});
    answers = [];
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () => {
      const next = answers.shift();
      return next instanceof Error
        ? new Response(next.message, { status: 500 })
        : Response.json(next);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: { add } },
        { provide: ConfirmationStore, useValue: { ask } },
        { provide: PromptStore, useValue: { ask: askUrl } },
        { provide: ToastStore, useValue: { show: vi.fn(), showFailure } },
      ],
    });
    store = TestBed.inject(BlueprintsStore);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it.each(['', 'plan'])('adds a workflow at once with the mode "%s"', async (mode) => {
    answers = [CATALOGS];
    const workflow = workflowWithMode(mode);
    await store.add(workflow);
    expect(ask).not.toHaveBeenCalled();
    expect(add).toHaveBeenCalledExactlyOnceWith(workflow, true);
  });

  it.each(['yolo', 'unknown'])('asks before adding one with the mode "%s"', async (mode) => {
    const workflow = workflowWithMode(mode);
    answers = [CATALOGS, CATALOGS];
    ask.mockResolvedValueOnce(false);
    await store.add(workflow);
    expect(ask.mock.calls[0][0].message).toContain('Implementation');
    expect(add).not.toHaveBeenCalled();
    ask.mockResolvedValueOnce(true);
    await store.add(workflow);
    expect(add).toHaveBeenCalledOnce();
  });

  it('adds nothing when the modes cannot be checked', async () => {
    answers = [new Error('no catalog')];
    await store.add(workflowWithMode('yolo'));
    expect(showFailure).toHaveBeenCalledOnce();
    expect(add).not.toHaveBeenCalled();
  });

  it('keeps the workflows read before when the remote does not answer', async () => {
    const known = { url: URL, workflows: [workflowWithMode('')], problems: [] };
    answers = [[known], new Error('offline')];
    await store.load();
    expect(store.repositories()).toEqual([known]);
    expect(store.failures()).toEqual({ [URL]: 'offline' });
    expect(store.refreshing().size).toBe(0);

    answers = [{ ...known, workflows: [] }];
    await store.refresh(URL);
    expect(store.repositories()[0].workflows).toEqual([]);
    expect(store.failures()).toEqual({});
  });

  it('connects the repository typed, and nothing when the user cancels', async () => {
    answers = [{ url: URL, workflows: [], problems: [] }];
    askUrl.mockResolvedValueOnce(undefined);
    await store.connect();
    expect(globalThis.fetch).not.toHaveBeenCalled();
    askUrl.mockResolvedValueOnce(URL);
    await store.connect();
    expect(store.repositories().map((repository) => repository.url)).toEqual([URL]);
  });
});
