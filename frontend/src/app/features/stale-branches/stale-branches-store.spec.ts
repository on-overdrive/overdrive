import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import type { Project } from '@backend/domain';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ProjectBranch } from './stale-branches';
import { StaleBranchesStore } from './stale-branches-store';

const refusal = new Error(
  JSON.stringify({ kind: 'hookFailed', message: 'the pre-push hook failed' }),
);

const branches = ['one', 'two', 'three'].map(
  (name) =>
    ({ projectId: 'project', branch: { name, remote: 'origin', commit: 'abc' } }) as ProjectBranch,
);

interface BranchRequest {
  name: string;
  withoutHooks: boolean;
}

describe('StaleBranchesStore', () => {
  // Outside the desktop window, so the store does not look for branches by itself.
  beforeEach(() => void vi.stubGlobal('_wails', undefined));

  afterEach(() => {
    setTransport(null);
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  /** A backend whose hook refuses every change, until it is skipped. */
  const setup = (answer: boolean) => {
    const requests: BranchRequest[] = [];
    setTransport({
      call: async (_object: number, _method: number, _window: string, options: unknown) => {
        const [request] = (options as { args: BranchRequest[] }).args;
        requests.push(request);
        if (!request.withoutHooks) {
          throw refusal;
        }
      },
    });
    vi.spyOn(TestBed.inject(ProjectsStore), 'find').mockReturnValue({
      id: 'project',
      path: '/project',
      baseBranch: 'main',
    } as Project);
    const ask = vi.spyOn(TestBed.inject(ConfirmationStore), 'ask').mockResolvedValue(answer);
    return { store: TestBed.inject(StaleBranchesStore), requests, ask };
  };

  it.each(['delete', 'restore'] as const)('asks once to %s branches without hooks', async (act) => {
    const { store, requests, ask } = setup(true);
    await store[act](branches);
    expect(ask).toHaveBeenCalledTimes(1);
    expect(requests.map(({ name, withoutHooks }) => [name, withoutHooks])).toEqual([
      ['one', false],
      ['one', true],
      ['two', true],
      ['three', true],
    ]);
  });

  it('stops when the user gives up', async () => {
    const { store, requests } = setup(false);
    await expect(store.delete(branches)).resolves.toBe(0);
    expect(requests).toHaveLength(1);
    expect(store.deleted()).toEqual([]);
  });
});
