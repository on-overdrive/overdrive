import { computed, DestroyRef, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { Service as SourceControlService, type StaleBranch } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ProjectsStore } from '@core/workspace/projects-store';
import {
  branchKey,
  hasNewStaleBranch,
  readDays,
  type ProjectStaleBranches,
} from './stale-branches';

const ENABLED_STORAGE_KEY = 'overdrive.staleBranches';
const DAYS_STORAGE_KEY = 'overdrive.staleBranches.days';
const DISMISSED_STORAGE_KEY = 'overdrive.staleBranches.dismissed';

/** How often the branches of every project are looked at again. */
const SCAN_INTERVAL_MILLISECONDS = 60 * 60 * 1000;

/**
 * The local and remote branches without a commit for a while, in every
 * project, and the dialog offering to delete them. Off by default; the
 * choice, the duration and the branches the user kept stay on this computer.
 */
@Injectable({ providedIn: 'root' })
export class StaleBranchesStore {
  private readonly projects = inject(ProjectsStore);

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
      this.repositories();
      untracked(() => (enabled ? void this.scan() : this.stale.set([])));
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

  /** Reads the stale branches of every git project; opens the dialog for new ones. */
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
    const stale = found.filter((project) => project.branches.length > 0);
    this.stale.set(stale);
    if (hasNewStaleBranch(stale, this.dismissed())) {
      this.open.set(true);
    }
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
