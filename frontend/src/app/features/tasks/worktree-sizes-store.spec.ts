import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import { TasksStore } from '@core/workspace/tasks-store';
import { TaskCardItemsStore } from './task-card-items-store';
import { WorktreeSizesStore } from './worktree-sizes-store';

/** The bytes of a folder; it stands for the backend. */
const measure = vi.fn<(path: string) => number>();

function task(worktreePath: string, status = TaskStatus.TaskStatusIdle): Task {
  return { id: worktreePath, worktreePath, status } as Task;
}

describe('WorktreeSizesStore', () => {
  const tasks = signal<Task[]>([]);

  beforeEach(() => {
    vi.useFakeTimers();
    localStorage.clear();
    measure.mockReset();
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation((_, options) => {
      const [path] = JSON.parse(String(options?.body)).args.args as [string];
      try {
        return Promise.resolve(Response.json(measure(path)));
      } catch (error) {
        return Promise.reject(error);
      }
    });
    TestBed.configureTestingModule({
      providers: [{ provide: TasksStore, useValue: { tasks } }],
    });
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function settle(): Promise<void> {
    TestBed.tick();
    await vi.advanceTimersByTimeAsync(100);
  }

  it('measures each folder once, and a new one once it is created', async () => {
    measure.mockReturnValue(2048);
    tasks.set([task('/a'), task('/a'), task('/b', TaskStatus.TaskStatusCreating)]);
    const store = TestBed.inject(WorktreeSizesStore);
    await settle();
    expect(measure.mock.calls).toEqual([['/a']]);
    expect(store.ofPath('/a')).toBe(2048);

    tasks.set([task('/a'), task('/b')]);
    await settle();
    expect(measure.mock.calls).toEqual([['/a'], ['/b']]);
  });

  it('goes on after a folder that cannot be read', async () => {
    measure.mockImplementation((path) => {
      if (path === '/a') {
        throw new Error('gone');
      }
      return 10;
    });
    tasks.set([task('/a'), task('/b')]);
    const store = TestBed.inject(WorktreeSizesStore);
    await settle();
    expect(store.ofPath('/a')).toBeUndefined();
    expect(store.ofPath('/b')).toBe(10);
  });

  it('measures nothing while the cards hide the size', async () => {
    measure.mockReturnValue(1);
    tasks.set([task('/a')]);
    const items = TestBed.inject(TaskCardItemsStore);
    items.toggle('size');
    TestBed.inject(WorktreeSizesStore);
    await settle();
    await vi.advanceTimersByTimeAsync(60 * 60_000);
    expect(measure).not.toHaveBeenCalled();

    items.toggle('size');
    await settle();
    expect(measure).toHaveBeenCalledOnce();
  });
});
