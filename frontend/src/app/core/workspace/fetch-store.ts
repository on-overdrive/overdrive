import { Injectable, effect, inject, signal, untracked } from '@angular/core';
import { Service as SourceControlService } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ProjectsStore } from './projects-store';

const MILLISECONDS_PER_MINUTE = 60_000;

/** Pause after launch before the first fetch, so starting stays quick. */
const FIRST_FETCH_DELAY_MILLISECONDS = 10_000;

/**
 * Fetches the remotes of the projects in the sidebar every few minutes, so
 * the branches know what they could pull. Worktrees share the repository of
 * their project: fetching the project updates them all.
 */
@Injectable({ providedIn: 'root' })
export class FetchStore {
  private readonly projects = inject(ProjectsStore);

  /** Minutes between two fetches; zero turns them off. */
  readonly intervalMinutes = signal(0);
  readonly fetching = signal(false);
  /** Counts the fetches done, for views to read their branches again. */
  readonly generation = signal(0);

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void SourceControlService.FetchInterval().then((minutes) => this.intervalMinutes.set(minutes));
    effect((onCleanup) => {
      const minutes = this.intervalMinutes();
      if (minutes <= 0) {
        return;
      }
      const fetchAll = () => untracked(() => void this.fetchProjects());
      const first = setTimeout(fetchAll, FIRST_FETCH_DELAY_MILLISECONDS);
      const timer = setInterval(() => {
        if (!document.hidden) {
          fetchAll();
        }
      }, minutes * MILLISECONDS_PER_MINUTE);
      onCleanup(() => {
        clearTimeout(first);
        clearInterval(timer);
      });
    });
  }

  async changeInterval(minutes: number): Promise<void> {
    this.intervalMinutes.set(minutes);
    await SourceControlService.SetFetchInterval(minutes);
  }

  /** Fetches the repository of one worktree, failing loudly: the user asked. */
  async fetch(worktreePath: string): Promise<void> {
    this.fetching.set(true);
    try {
      await SourceControlService.Fetch(worktreePath);
    } finally {
      this.fetching.set(false);
      this.generation.update((generation) => generation + 1);
    }
  }

  /** Fetches every project in turn; an unreachable remote is skipped quietly. */
  private async fetchProjects(): Promise<void> {
    if (this.fetching()) {
      return;
    }
    this.fetching.set(true);
    try {
      for (const project of this.projects.visible()) {
        await SourceControlService.Fetch(project.path).catch(() => undefined);
      }
    } finally {
      this.fetching.set(false);
      this.generation.update((generation) => generation + 1);
    }
  }
}
