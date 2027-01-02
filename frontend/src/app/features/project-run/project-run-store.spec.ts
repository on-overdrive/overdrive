import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { ProjectRunStore } from './project-run-store';

describe('ProjectRunStore', () => {
  const task = { id: 'task', projectId: 'web', worktreePath: '/web' } as Task;
  afterEach(() => vi.restoreAllMocks());

  it.each([
    { command: 'npm start', unchecked: false, asks: false },
    { command: 'npm start', unchecked: true, asks: true },
    { command: '', unchecked: false, asks: true },
  ])('asks for $command, unchecked $unchecked: $asks', async ({ command, unchecked, asks }) => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      Response.json({ command, unchecked, interpreter: '', suggestion: { command: '' } }),
    );
    for (const provide of [LayoutsStore, TerminalStatesStore, ToastStore]) {
      TestBed.overrideProvider(provide, { useValue: {} });
    }
    const store = TestBed.inject(ProjectRunStore);
    const start = vi.spyOn(store, 'start').mockResolvedValue(undefined);
    await store.run(task);
    expect(store.configuring()).toBe(asks ? task : undefined);
    expect(start).toHaveBeenCalledTimes(asks ? 0 : 1);
  });
});
