import { computed, DestroyRef, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { Service as SourceControlService, type StaleBranch } from '@backend/features/sourcecontrol';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { WithoutHooks, type HookedAction } from '@core/dialogs/without-hooks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import {
  branchKey,
  cleanPattern,
  DEFAULT_KEPT_PATTERNS,
  hasNewStaleBranch,
  readDays,
  type ProjectBranch,
  type ProjectStaleBranches,
} from './stale-branches';

const ENABLED_STORAGE_KEY = 'overdrive.staleBranches';
const DAYS_STORAGE_KEY = 'overdrive.staleBranches.days';
const DISMISSED_STORAGE_KEY = 'overdrive.staleBranches.dismissed';
const KEPT_STORAGE_KEY = 'overdrive.staleBranches.kept';

/** How long the message of a deletion offers to undo it. */
const UNDO_DURATION_MILLISECONDS = 30_000;

/** How often the branches of every project are looked at again. */
const SCAN_INTERVAL_MILLISECONDS = 60 * 60 * 1000;

type BranchChange = (withoutHooks: boolean) => Promise<void>;

/** Whether the user chose not to go on without the hook that failed. */
const givenUp = (error: unknown) => readFailure(error).kind === 'hookFailed';

/**
 * The local and remote branches without a commit for a while, in every
 * project, and the dialog offering to delete them. Off by default; the
 * choice, the duration and the branches the user kept stay on this computer.
 */
@Injectable({ providedIn: 'root' })
export class StaleBranchesStore {
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly withoutHooks = inject(WithoutHooks);
  private readonly unpromptedDialogs = inject(UnpromptedDialogs);

  readonly enabled = signal(readStored(ENABLED_STORAGE_KEY) === 'true');
  /** Days without a commit before a branch counts as stale. */
  readonly days = signal(readDays(readStored(DAYS_STORAGE_KEY)));
  readonly stale = signal<ProjectStaleBranches[]>([]);
  readonly count = computed(() =>
    this.stale().reduce((total, project) => total + project.branches.length, 0),
  );
  /** Whether the dialog of the stale branches shows. */
  readonly open = signal(false);
  private readonly dismissed = signal<ReadonlySet<string>>(readDismissed());
  /** Patterns of the branches never offered, such as release/*. */
  readonly kept = signal<readonly string[]>(readKept());
  /** The branches deleted since launch, the last first, that can still be restored. */
  readonly deleted = signal<ProjectBranch[]>([]);
  readonly deleting = signal(false);

  /** The git projects, by path, so a rename alone does not scan again. */
  private readonly repositories = computed(
    () =>
      this.projects
        .projects()
        .filter((project) => project.gitRepository)
        .map((project) => ({ id: project.id, path: project.path, baseBranch: project.baseBranch })),
    { equal: (left, right) => JSON.stringify(left) === JSON.stringify(right) },
  );

  constructor() {
    effect(() => {
      const enabled = this.enabled();
      this.days();
      this.kept();
      this.repositories();
      untracked(() => (enabled ? void this.scan() : this.stale.set([])));
    });
    effect(() => {
      const isNew = hasNewStaleBranch(this.stale(), this.dismissed());
      if (isNew && this.unpromptedDialogs.allowed()) {
        untracked(() => this.open.set(true));
      }
    });
    const timer = setInterval(() => {
      if (this.enabled() && !document.hidden) {
        void this.scan();
      }
    }, SCAN_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
  }

  setEnabled(enabled: boolean): void {
    this.enabled.set(enabled);
    if (!enabled) {
      this.open.set(false);
    }
    writeStored(ENABLED_STORAGE_KEY, String(enabled));
  }

  setDays(days: number): void {
    this.days.set(days);
    writeStored(DAYS_STORAGE_KEY, String(days));
  }

  /** Keeps a pattern for good; its branches leave the list at once. */
  addKept(typed: string): void {
    const pattern = cleanPattern(typed);
    if (!pattern || this.kept().includes(pattern)) {
      return;
    }
    this.setKept([...this.kept(), pattern]);
  }

  removeKept(pattern: string): void {
    this.setKept(this.kept().filter((kept) => kept !== pattern));
  }

  resetKept(): void {
    this.setKept(DEFAULT_KEPT_PATTERNS);
  }

  /** Keeps one branch for good, by its name, and takes it off the list. */
  keep(projectId: string, branch: StaleBranch): void {
    this.forget(projectId, branch);
    this.addKept(branch.name);
  }

  private setKept(patterns: readonly string[]): void {
    this.kept.set(patterns);
    writeStored(KEPT_STORAGE_KEY, JSON.stringify(patterns));
  }

  /**
   * Deletes branches one after the other, a failure leaving the others
   * going, then offers to undo. Returns how many went.
   */
  async delete(selected: ProjectBranch[]): Promise<number> {
    this.deleting.set(true);
    const deleted: ProjectBranch[] = [];
    const push = this.pushes('delete');
    try {
      for (const { projectId, branch } of selected) {
        const project = this.projects.find(projectId);
        if (!project) {
          continue;
        }
        try {
          await push((withoutHooks) =>
            SourceControlService.DeleteBranch({
              repositoryPath: project.path,
              name: branch.name,
              remote: branch.remote,
              commit: branch.commit,
              baseBranch: project.baseBranch,
              kept: [...this.kept()],
              withoutHooks,
            }),
          );
          this.forget(projectId, branch);
          deleted.push({ projectId, branch });
        } catch (error) {
          this.toasts.showFailure(error);
          if (givenUp(error)) {
            break;
          }
        }
      }
    } finally {
      this.deleting.set(false);
    }
    if (deleted.length > 0) {
      this.deleted.update((earlier) => [...deleted, ...earlier]);
      this.toasts.show(
        this.i18n.t('{count} branches deleted', { count: deleted.length }),
        'success',
        { label: this.i18n.t('Undo'), run: () => void this.restore(deleted) },
        UNDO_DURATION_MILLISECONDS,
      );
    }
    return deleted.length;
  }

  /** Creates branches deleted earlier again, on the commit they were on. */
  async restore(branches: ProjectBranch[]): Promise<void> {
    let restored = 0;
    const push = this.pushes('restore');
    for (const { projectId, branch } of branches) {
      const project = this.projects.find(projectId);
      if (!project) {
        continue;
      }
      try {
        await push((withoutHooks) =>
          SourceControlService.RestoreBranch({
            repositoryPath: project.path,
            name: branch.name,
            remote: branch.remote,
            commit: branch.commit,
            withoutHooks,
          }),
        );
        restored++;
        const key = branchKey(projectId, branch);
        this.deleted.update((deleted) =>
          deleted.filter((entry) => branchKey(entry.projectId, entry.branch) !== key),
        );
      } catch (error) {
        this.toasts.showFailure(error);
        if (givenUp(error)) {
          break;
        }
      }
    }
    if (restored > 0) {
      this.toasts.show(this.i18n.t('{count} branches restored', { count: restored }), 'success');
    }
  }

  /** Runs the changes of several branches; going on without hooks holds for those left. */
  private pushes(action: HookedAction): (change: BranchChange) => Promise<void> {
    let skipped = false;
    return (change) =>
      this.withoutHooks.offer(
        action,
        () => change(skipped),
        () => {
          skipped = true;
          return change(true);
        },
      );
  }

  show(): void {
    this.open.set(true);
  }

  /**
   * Closes the dialog; the branches it offered are not offered again on their
   * own. Only the branches still stale are remembered, so the list stays short.
   */
  close(): void {
    const dismissed = new Set<string>();
    for (const { projectId, branches } of this.stale()) {
      for (const branch of branches) {
        dismissed.add(branchKey(projectId, branch));
      }
    }
    this.dismissed.set(dismissed);
    this.open.set(false);
    writeStored(DISMISSED_STORAGE_KEY, JSON.stringify([...dismissed]));
  }

  /** Forgets a branch just deleted, without reading every project again. */
  forget(projectId: string, deleted: StaleBranch): void {
    const key = branchKey(projectId, deleted);
    this.stale.update((projects) =>
      projects
        .map((project) => ({
          ...project,
          branches: project.branches.filter(
            (branch) => branchKey(project.projectId, branch) !== key,
          ),
        }))
        .filter((project) => project.branches.length > 0),
    );
  }

  /** Reads the stale branches of every git project. */
  async scan(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const days = this.days();
    const found = await Promise.all(
      this.repositories().map(async (repository) => {
        try {
          const branches = await SourceControlService.StaleBranches({
            repositoryPath: repository.path,
            baseBranch: repository.baseBranch,
            olderThanDays: days,
            kept: [...this.kept()],
          });
          return { projectId: repository.id, branches: branches ?? [] };
        } catch {
          // A project whose folder is gone has nothing to offer.
          return { projectId: repository.id, branches: [] };
        }
      }),
    );
    if (!this.enabled() || days !== this.days()) {
      return;
    }
    this.stale.set(found.filter((project) => project.branches.length > 0));
  }
}

function readStored(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStored(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Without storage, the choice lasts until the window closes.
  }
}

function readDismissed(): ReadonlySet<string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(DISMISSED_STORAGE_KEY) ?? '[]');
    return new Set(Array.isArray(stored) ? stored.filter((key) => typeof key === 'string') : []);
  } catch {
    return new Set();
  }
}

function readKept(): readonly string[] {
  try {
    const stored = localStorage.getItem(KEPT_STORAGE_KEY);
    if (stored === null) {
      return DEFAULT_KEPT_PATTERNS;
    }
    const parsed: unknown = JSON.parse(stored);
    return Array.isArray(parsed)
      ? parsed.filter((pattern): pattern is string => typeof pattern === 'string')
      : DEFAULT_KEPT_PATTERNS;
  } catch {
    return DEFAULT_KEPT_PATTERNS;
  }
}
