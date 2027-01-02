import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ComparisonBaseStore } from '@core/workspace/comparison-base-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TaskChanges } from './task-changes';

const task = { id: 'task', projectId: 'shop', worktreePath: '/work' } as Task;

describe('the changes of a task', () => {
  const backend = vi.fn<(...values: unknown[]) => unknown>();
  let chosen: string;
  let changes: TaskChanges;

  beforeEach(() => {
    chosen = '';
    backend.mockReset();
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const answer = await backend(...JSON.parse(String(options?.body)).args.args);
      return answer instanceof Error
        ? new Response(answer.message, { status: 422 })
        : Response.json(answer);
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ComparisonBaseStore,
          useValue: { loaded: Promise.resolve(), chosenFor: () => chosen },
        },
        { provide: ProjectsStore, useValue: { find: () => ({ baseBranch: 'main' }) } },
      ],
    });
    changes = TestBed.inject(TaskChanges);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('are read against the base of the review', async () => {
    backend.mockReturnValue(false);
    expect(changes.of('task')).toBeUndefined();
    expect(await changes.read(task)).toBe(false);
    expect(changes.of('task')).toBe(false);
    chosen = 'develop';
    await changes.read(task);
    expect(backend.mock.calls).toEqual([
      ['/work', 'main'],
      ['/work', 'develop'],
    ]);
  });

  it('are left to the review when nothing tells', async () => {
    backend.mockReturnValue(new Error('no base'));
    expect(await changes.read(task)).toBe(true);
    backend.mockClear();
    expect(await changes.read({ ...task, worktreePath: '' })).toBe(true);
    expect(backend).not.toHaveBeenCalled();
  });

  it('are those of the last reading', async () => {
    let finish = (_: boolean): void => undefined;
    backend.mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    backend.mockReturnValueOnce(true);
    const slow = changes.read(task);
    await vi.waitFor(() => expect(backend).toHaveBeenCalledOnce());
    await changes.read(task);
    finish(false);
    await slow;
    expect(changes.of('task')).toBe(true);
  });
});
