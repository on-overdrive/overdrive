import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TerminalRole } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ResumeGuard } from '@core/workspace/resume-guard';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { agentTerminalId } from '@features/layout/terminal-states-store';
import { ReviewCommentsStore } from './review-comments-store';

describe('ReviewCommentsStore', () => {
  const layouts = signal<Record<string, unknown>>({});
  const decide = vi.fn();
  let running: boolean;
  let calls: unknown[][];
  let store: ReviewCommentsStore;

  beforeEach(() => {
    layouts.set({});
    decide.mockReset().mockResolvedValue('resume');
    running = true;
    calls = [];
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values = JSON.parse(String(options?.body)).args.args as unknown[];
      calls.push(values);
      // Only the question whether the agent runs has the task alone.
      return Response.json(values.length === 1 && values[0] === 'task' ? running : null);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { selectedTask: signal({ id: 'task' }) } },
        { provide: LayoutsStore, useValue: { layouts, reveal: vi.fn() } },
        { provide: PanelsStore, useValue: { closeReview: vi.fn() } },
        { provide: ResumeGuard, useValue: { decide } },
        { provide: ToastStore, useValue: { show: vi.fn(), showFailure: vi.fn() } },
      ],
    });
    store = TestBed.inject(ReviewCommentsStore);
    store.startDraft('hello.sh', { side: 'modified', start: 1, end: 1, text: '' } as never);
    store.addDraft('In JavaScript');
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('sends the review of a task never opened, whose layout is not read', async () => {
    expect(store.agentTerminalId()).toBe(agentTerminalId('task'));
    await store.send();
    expect(calls.at(-1)).toEqual([
      'task',
      agentTerminalId('task'),
      expect.stringContaining('In JavaScript'),
    ]);
    expect(store.comments()).toHaveLength(0);
  });

  it('starts a stopped agent again with the review', async () => {
    running = false;
    await store.send();
    expect(calls.at(-1)).toEqual([
      {
        taskId: 'task',
        message: expect.stringContaining('In JavaScript'),
        startFresh: false,
        stageId: '',
      },
    ]);
  });

  it.each([true, false])('sends the task back once its agent has it, running: %s', async (runs) => {
    running = runs;
    const sent = vi.fn();
    store.changeRequest.set({ note: 'Back to work', stageId: 'build', sent });
    await store.send();
    expect(calls.at(-1)).toEqual([
      expect.objectContaining({
        message: expect.stringContaining('Back to work'),
        stageId: 'build',
      }),
    ]);
    expect(sent).toHaveBeenCalledOnce();
  });

  it('keeps the comments when the user would rather not resume the agent', async () => {
    running = false;
    decide.mockResolvedValue('cancel');
    const sent = vi.fn();
    store.changeRequest.set({ note: '', stageId: 'build', sent });
    await store.send();
    expect(calls).toHaveLength(1);
    expect(sent).not.toHaveBeenCalled();
    expect(store.comments()).toHaveLength(1);
    expect(store.sending()).toBe(false);
  });

  it('has nobody to send to in a task without an agent', () => {
    const shell = { paneId: 'shell', role: TerminalRole.TerminalRoleShell };
    layouts.set({ task: { tabs: [{ id: 'tab', title: '', root: shell }], activeTabId: 'tab' } });
    expect(store.agentTerminalId()).toBe('');
  });
});
