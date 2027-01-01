import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskKind, type Project, type Task } from '@backend/domain';
import type { Review } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { OnboardingStore } from '@features/onboarding/onboarding-store';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { StaleWorktreesStore } from '@features/stale-worktrees/stale-worktrees-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';

const PROJECT = {
  id: 'project',
  path: '/project',
  baseBranch: 'main',
  gitRepository: true,
} as Project;
const MERGED_TASK = {
  id: 'task',
  projectId: 'project',
  branch: 'feature',
  kind: TaskKind.TaskKindWorktree,
} as Task;
const MERGED_REVIEW = {
  pullRequest: { state: 'merged', mergedAt: '2026-01-01T10:00:00Z' },
} as Review;
const STALE_BRANCH = { name: 'old', remote: '', lastCommitAt: '2026-01-01T10:00:00Z' };

/** Shows a dialog from a template, as the workspace does. */
@Component({
  selector: 'app-other-dialog',
  imports: [DialogFrame],
  template: `@if (shown()) {
    <app-dialog-frame title="Another dialog" />
  }`,
})
class OtherDialog {
  readonly shown = signal(true);
}

describe('the dialogs that open on their own', () => {
  const projects = signal<Project[]>([]);
  const tasks = signal<Task[]>([]);

  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem('overdrive.staleBranches', 'true');
    (window as { _wails?: unknown })._wails = {};
    vi.spyOn(globalThis, 'fetch').mockImplementation(() =>
      Promise.resolve(Response.json([STALE_BRANCH])),
    );
    projects.set([]);
    tasks.set([]);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ProjectsStore,
          useValue: { projects, find: () => projects()[0], refresh: () => Promise.resolve() },
        },
        { provide: TasksStore, useValue: { tasks, refresh: () => Promise.resolve() } },
        { provide: ReviewsStore, useValue: { reviewOf: () => MERGED_REVIEW } },
      ],
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  const stores = [
    { name: 'stale branches', type: StaleBranchesStore },
    { name: 'stale worktrees', type: StaleWorktreesStore },
  ] as const;

  /** Adds a project with a stale branch and a stale worktree, and waits for both to be found. */
  async function addStaleProject(): Promise<void> {
    projects.set([PROJECT]);
    tasks.set([MERGED_TASK]);
    TestBed.tick();
    await vi.waitFor(() => {
      expect(TestBed.inject(StaleBranchesStore).count()).toBe(1);
      expect(TestBed.inject(StaleWorktreesStore).stale()).toHaveLength(1);
    });
    TestBed.tick();
  }

  describe.each(stores)('$name', ({ type }) => {
    it('open when something is found', async () => {
      const store = TestBed.inject<{ open(): boolean }>(type);
      await addStaleProject();
      expect(store.open()).toBe(true);
    });

    it('stay closed during the setup and the rest of its session', async () => {
      const store = TestBed.inject<{ open(): boolean }>(type);
      const onboarding = TestBed.inject(OnboardingStore);
      onboarding.show();
      await addStaleProject();
      expect(store.open()).toBe(false);
      await onboarding.finish();
      TestBed.tick();
      expect(store.open()).toBe(false);
    });

    it('open after the setup when the user asks', async () => {
      const store = TestBed.inject<{ open(): boolean; show(): void }>(type);
      TestBed.inject(OnboardingStore).show();
      await addStaleProject();
      store.show();
      expect(store.open()).toBe(true);
    });

    it('wait until no other dialog is open', async () => {
      const store = TestBed.inject<{ open(): boolean }>(type);
      const other = TestBed.createComponent(OtherDialog);
      other.detectChanges();
      await addStaleProject();
      expect(store.open()).toBe(false);
      other.componentInstance.shown.set(false);
      other.detectChanges();
      TestBed.tick();
      expect(store.open()).toBe(true);
    });

    it('do not open again once closed', async () => {
      const store = TestBed.inject<{ open(): boolean; close(): void }>(type);
      await addStaleProject();
      store.close();
      TestBed.tick();
      expect(store.open()).toBe(false);
    });
  });
});
