import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import { Service as UsageService, type PromptCache } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { cachesByProject, type ProjectCache } from './prompt-caches';
import { TasksStore } from './tasks-store';

/** Pause between two readings of the transcripts, which agents write as they go. */
const READ_INTERVAL_MILLISECONDS = 60_000;
/** Pause between two updates of the time left, shown in minutes. */
const TICK_MILLISECONDS = 10_000;
/** Wait after an agent event, so a burst of them reads the transcripts once. */
const EVENT_DELAY_MILLISECONDS = 2_000;

/**
 * Which workspaces still have a warm Claude Code prompt cache, read from the
 * transcripts: resuming an agent there before it expires costs less.
 */
@Injectable({ providedIn: 'root' })
export class PromptCacheStore {
  private readonly tasks = inject(TasksStore);
  private readonly caches = signal<PromptCache[]>([]);
  readonly now = signal(Date.now());
  private pendingRead: ReturnType<typeof setTimeout> | undefined;

  /** The worktrees to read, as one string so that a status change does not count. */
  private readonly worktreePaths = computed(() =>
    [...new Set(this.tasks.tasks().map((task) => task.worktreePath))]
      .filter((path) => path !== '')
      .join('\n'),
  );

  readonly byProject = computed(() =>
    cachesByProject(this.tasks.tasks(), this.caches(), this.now()),
  );

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    // At launch once the tasks load, then for each new workspace.
    effect(() => {
      this.worktreePaths();
      untracked(() => void this.read());
    });
    setInterval(() => void this.read(), READ_INTERVAL_MILLISECONDS);
    setInterval(() => this.now.set(Date.now()), TICK_MILLISECONDS);
    // An answer of an agent starts its cache again.
    onRuntimeEvent('usage:changed', () => this.readSoon());
    onRuntimeEvent('agent:status-changed', () => this.readSoon());
  }

  of(projectId: string): ProjectCache | undefined {
    return this.byProject().get(projectId);
  }

  private readSoon(): void {
    clearTimeout(this.pendingRead);
    this.pendingRead = setTimeout(() => void this.read(), EVENT_DELAY_MILLISECONDS);
  }

  private async read(): Promise<void> {
    const paths = this.worktreePaths()
      .split('\n')
      .filter((path) => path !== '');
    try {
      this.caches.set(paths.length > 0 ? ((await UsageService.PromptCaches(paths)) ?? []) : []);
      this.now.set(Date.now());
    } catch {
      // Unreadable transcripts only hide the indicator until the next reading.
    }
  }
}
