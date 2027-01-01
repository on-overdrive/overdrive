import { Component, inject, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { StaleBranchesDialog } from '@features/stale-branches/stale-branches-dialog/stale-branches-dialog';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { ConfirmationDialog } from './confirmation-dialog/confirmation-dialog';

const PROJECT = {
  id: 'project',
  name: 'project',
  path: '/project',
  baseBranch: 'main',
  gitRepository: true,
} as Project;
const STALE_BRANCHES = ['one', 'two'].map((name) => ({
  name,
  remote: 'origin',
  commit: 'abc',
  lastCommitAt: '2026-01-01T10:00:00Z',
}));
const HOOK_FAILURE = new Error(
  JSON.stringify({ kind: 'hookFailed', message: 'the pre-push hook failed' }),
);

const CLEANUP = 'Clean up old branches';
const HOOK = 'A git hook of the project failed';

/** The two dialogs, in the order of the workspace. */
@Component({
  selector: 'app-dialogs',
  imports: [StaleBranchesDialog, ConfirmationDialog],
  template: `@if (staleBranches.open()) {
      <app-stale-branches-dialog />
    }
    <app-confirmation-dialog />`,
})
class Dialogs {
  readonly staleBranches = inject(StaleBranchesStore);
}

describe('the cleanup of old branches and the dialog of a failed hook', () => {
  let fixture: ComponentFixture<Dialogs>;
  let store: StaleBranchesStore;
  let confirmations: ConfirmationStore;
  const projects = signal<Project[]>([]);

  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem('overdrive.staleBranches', 'true');
    vi.stubGlobal('_wails', {});
    setTransport({
      call: async (_object: number, _method: number, _window: string, options: unknown) => {
        const [request] = (
          options as { args: { olderThanDays?: number; withoutHooks?: boolean }[] }
        ).args;
        if (request.olderThanDays !== undefined) {
          return STALE_BRANCHES;
        }
        if (!request.withoutHooks) {
          throw HOOK_FAILURE;
        }
        return undefined;
      },
    });
    projects.set([PROJECT]);
    TestBed.configureTestingModule({
      providers: [{ provide: ProjectsStore, useValue: { projects, find: () => PROJECT } }],
    });
    store = TestBed.inject(StaleBranchesStore);
    confirmations = TestBed.inject(ConfirmationStore);
    fixture = TestBed.createComponent(Dialogs);
  });

  afterEach(() => {
    setTransport(null);
    vi.unstubAllGlobals();
    localStorage.clear();
  });

  /** The titles of the dialogs shown, the one on top last. */
  const shown = () =>
    [...fixture.nativeElement.querySelectorAll('[role=dialog]')].map((dialog: Element) =>
      dialog.getAttribute('aria-label'),
    );
  const expectShown = (titles: string[]) =>
    vi.waitFor(async () => {
      await fixture.whenStable();
      expect(shown()).toEqual(titles);
    });
  const remoteBranch = (index: number) => ({
    projectId: PROJECT.id,
    branch: store.stale()[0].branches[index],
  });
  const pressEscape = () =>
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }));

  it('shows the hook over the cleanup, and the cleanup again after the answer', async () => {
    await expectShown([CLEANUP]);
    const deletion = store.delete([remoteBranch(0)]);
    await expectShown([CLEANUP, HOOK]);
    confirmations.answer(false);
    await expect(deletion).resolves.toBe(0);
    await expectShown([CLEANUP]);
  });

  it('keeps the cleanup closed once dismissed under the hook', async () => {
    await expectShown([CLEANUP]);
    const deletion = store.delete([remoteBranch(0), remoteBranch(1)]);
    await expectShown([CLEANUP, HOOK]);
    store.close();
    await expectShown([HOOK]);
    confirmations.answer(true);
    await expect(deletion).resolves.toBe(2);
    await expectShown([]);
  });

  it('keeps the cleanup closed when a hook stops an undo after it', async () => {
    await expectShown([CLEANUP]);
    const branch = remoteBranch(0);
    const deletion = store.delete([branch]);
    await expectShown([CLEANUP, HOOK]);
    confirmations.answer(true);
    await deletion;
    store.close();
    await expectShown([]);
    const undo = store.restore([branch]);
    await expectShown([HOOK]);
    confirmations.answer(false);
    await undo;
    await expectShown([]);
  });

  it('waits under the hook of another action, then opens', async () => {
    const answer = confirmations.ask({
      title: HOOK,
      message: '',
      confirmLabel: '',
      tone: 'danger',
    });
    await vi.waitFor(() => expect(store.count()).toBe(2));
    await expectShown([HOOK]);
    confirmations.answer(false);
    await answer;
    await expectShown([CLEANUP]);
  });

  it('answers the hook with Escape, and leaves the cleanup open', async () => {
    await expectShown([CLEANUP]);
    const deletion = store.delete([remoteBranch(0)]);
    await expectShown([CLEANUP, HOOK]);
    pressEscape();
    await expect(deletion).resolves.toBe(0);
    await expectShown([CLEANUP]);
    pressEscape();
    await expectShown([]);
  });
});
