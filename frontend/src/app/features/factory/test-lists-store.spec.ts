import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TestResult } from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { TestListsStore } from './test-lists-store';

describe('TestListsStore', () => {
  const backend = vi.fn<(...values: unknown[]) => unknown>();
  const showFailure = vi.fn();
  let store: TestListsStore;

  beforeEach(() => {
    backend.mockReset();
    showFailure.mockReset();
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const answer = backend(...JSON.parse(String(options?.body)).args.args);
      return answer instanceof Error
        ? new Response(answer.message, { status: 422 })
        : Response.json(await answer);
    });
    TestBed.configureTestingModule({
      providers: [{ provide: ToastStore, useValue: { showFailure } }],
    });
    store = TestBed.inject(TestListsStore);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('saves the changes in order, and shows the list after each', async () => {
    const calls: unknown[][] = [];
    backend.mockImplementation((...values) => {
      calls.push(values);
      return values.length === 1 ? { taskId: 'task', cases: [] } : null;
    });
    void store.check('task', 1, TestResult.TestFailed, 'Still 50');
    void store.remove('task', 2);
    await store.whenSaved();
    expect(calls).toEqual([['task', 1, 'failed', 'Still 50'], ['task'], ['task', 2], ['task']]);
    expect(store.listOf('task')).toEqual({ taskId: 'task', cases: [] });
    expect(store.listOf('other')).toBeUndefined();
  });

  it('tells what was refused, and goes on with the next change', async () => {
    backend.mockImplementation((...values) =>
      values.length === 3 ? new Error('say what to do') : { taskId: 'task', cases: [] },
    );
    expect(await store.add('task', { action: '', expected: '' })).toBe(false);
    expect(showFailure).toHaveBeenCalledOnce();
    expect(await store.remove('task', 1)).toBe(true);
  });
});
