import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AttentionReporter } from './attention-reporter';
import { BotsStore } from './bots-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

describe('AttentionReporter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it('reports the task of the bot on screen, so its questions count as seen', () => {
    vi.stubGlobal('_wails', {});
    const reported: unknown[] = [];
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_url, options) => {
      reported.push(JSON.parse(String(options?.body)).args.args[0]);
      return Response.json(null);
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: BotsStore,
          useValue: {
            enabled: signal(true),
            find: (id: string) => (id === 'bot' ? { id, taskId: 'bot-task' } : undefined),
            statusOf: () => 'idle',
          },
        },
        {
          provide: TasksStore,
          useValue: { selectedTask: signal(undefined), acknowledge: vi.fn(), markSeen: vi.fn() },
        },
      ],
    });
    const selection = TestBed.inject(SelectionStore);
    selection.select('task');
    TestBed.inject(AttentionReporter);
    TestBed.tick();
    selection.selectBot('bot');
    TestBed.tick();
    expect(reported).toEqual(['task', 'bot-task']);
  });
});
