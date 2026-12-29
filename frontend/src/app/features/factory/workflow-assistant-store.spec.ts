import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { FactoryStore } from './factory-store';
import { WorkflowAssistantStore } from './workflow-assistant-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = {
  ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text),
  id: 'simple',
} as Workflow;
const renamed = { ...simple, name: 'Better' };

describe('WorkflowAssistantStore', () => {
  const workflow = signal<Workflow>(simple);
  const replace = vi.fn();
  const restore = vi.fn();
  const ask = vi.fn();
  const show = vi.fn();
  const showFailure = vi.fn();
  let answers: unknown[];
  let requests: { question: string; exchanges: unknown[]; workflow: Workflow }[];
  let store: WorkflowAssistantStore;

  beforeEach(() => {
    vi.clearAllMocks();
    workflow.set(simple);
    answers = [];
    requests = [];
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_url, options) => {
      const request = JSON.parse(String(options?.body)).args.args[0];
      if (request) {
        requests.push(request);
      }
      return Response.json(answers.shift());
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: { workflow, workflows: () => [workflow()], replace, restore },
        },
        {
          provide: AgentsStore,
          useValue: { defaultProvider: () => 'claude-code', displayName: () => 'Claude Code' },
        },
        { provide: ConfirmationStore, useValue: { ask } },
        { provide: ToastStore, useValue: { show, showFailure } },
      ],
    });
    store = TestBed.inject(WorkflowAssistantStore);
  });

  afterEach(() => vi.restoreAllMocks());

  it('applies the change, then undoes it and forgets it', async () => {
    answers = [
      { explanation: 'Renamed.', workflow: renamed },
      { explanation: 'Fine.', workflow: null },
    ];
    expect(await store.ask('a better name')).toBe(true);
    expect(requests[0].workflow.input?.source).toBe('manual');
    expect(replace).toHaveBeenCalledExactlyOnceWith(renamed);
    expect(store.answer()).toMatchObject({ explanation: 'Renamed.', before: simple });
    await store.undo();
    expect(restore).toHaveBeenCalledExactlyOnceWith(simple);
    expect(store.answer()).toBeUndefined();
    await store.ask('is it good?');
    expect(requests[1].exchanges).toEqual([]);
    expect(store.answer()?.before).toBeUndefined();
    expect(replace).toHaveBeenCalledOnce();
  });

  it('follows up on what was said before', async () => {
    answers = [
      { explanation: 'Which one?', workflow: null },
      { explanation: 'Done.', workflow: null },
    ];
    await store.ask('improve it');
    await store.ask('the review');
    expect(requests[1].exchanges).toEqual([{ question: 'improve it', explanation: 'Which one?' }]);
  });

  it('never loses what the user changed meanwhile', async () => {
    answers = [{ explanation: 'Renamed.', workflow: renamed }];
    const asked = store.ask('a better name');
    workflow.set({ ...simple, icon: 'plan' });
    expect(await asked).toBe(false);
    expect(replace).not.toHaveBeenCalled();
    expect(show).toHaveBeenCalledOnce();
  });

  it('asks before a stage works without permission', async () => {
    const agent = { providerIdentifier: 'claude-code', model: '', effort: '', mode: 'bypass' };
    const stages = simple.stages!.map((stage, index) =>
      index === 0 ? { ...stage, agent } : stage,
    );
    answers = [
      { explanation: 'Faster.', workflow: { ...simple, stages } },
      { 'claude-code': { modes: [{ identifier: 'bypass', dangerous: true }] } },
    ];
    ask.mockResolvedValue(false);
    expect(await store.ask('go faster')).toBe(false);
    expect(ask).toHaveBeenCalledOnce();
    expect(replace).not.toHaveBeenCalled();
    expect(store.pending()).toBe(false);
  });

  it('ignores the answer to a request that was stopped', async () => {
    answers = [{ explanation: 'Renamed.', workflow: renamed }];
    const asked = store.ask('a better name');
    store.stop();
    expect(await asked).toBe(false);
    expect(replace).not.toHaveBeenCalled();
    expect(showFailure).not.toHaveBeenCalled();
  });
});
