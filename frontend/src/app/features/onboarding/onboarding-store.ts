import { Injectable, inject, signal } from '@angular/core';
import { Service as OnboardingService, type Candidate } from '@backend/features/onboarding';
import { Service as ProjectsService } from '@backend/features/projects';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { TourStore } from './tour-store';

/** What an import brought: projects added, sessions made resumable, failures. */
export interface ImportOutcome {
  projects: number;
  sessions: number;
  failures: string[];
}

/**
 * The welcome of a first launch: language and theme, the folders where
 * agents already ran offered as projects, the default agent and the source
 * control. It opens once, for a user without projects, and again on demand.
 */
@Injectable({ providedIn: 'root' })
export class OnboardingStore {
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly tour = inject(TourStore);
  private readonly unpromptedDialogs = inject(UnpromptedDialogs);
  /** Whether the welcome is the one of a first launch, which the tour follows. */
  private firstLaunch = false;

  readonly open = signal(false);
  readonly candidates = signal<Candidate[]>([]);
  readonly discovering = signal(false);
  /** The folders already added during this welcome. */
  readonly imported = signal<ReadonlySet<string>>(new Set());

  /** Opens the welcome on a first launch; a user who has projects already is not welcomed. */
  async start(): Promise<void> {
    if (!inDesktopHost() || (await OnboardingService.Completed())) {
      return;
    }
    const projects = (await ProjectsService.List()) ?? [];
    if (projects.length > 0) {
      await OnboardingService.Complete();
      return;
    }
    this.firstLaunch = true;
    this.show();
  }

  show(): void {
    this.unpromptedDialogs.silenceForSession();
    this.open.set(true);
    void this.discover();
  }

  /** Looks for the folders where Claude Code, Codex and OpenCode ran. */
  async discover(): Promise<void> {
    this.discovering.set(true);
    try {
      this.candidates.set((await OnboardingService.Discover()) ?? []);
    } finally {
      this.discovering.set(false);
    }
  }

  /** Adds the folders as projects, with their sessions when asked. */
  async importFolders(paths: string[], withSessions: boolean): Promise<ImportOutcome> {
    const outcome: ImportOutcome = { projects: 0, sessions: 0, failures: [] };
    for (const path of paths) {
      try {
        const result = await OnboardingService.Import({ path, withSessions });
        outcome.projects++;
        outcome.sessions += result.sessions;
        this.imported.update((imported) => new Set([...imported, path]));
      } catch {
        outcome.failures.push(path);
      }
    }
    await Promise.all([this.projects.refresh(), this.tasks.refresh()]);
    return outcome;
  }

  /** Closes the welcome for good, finished or skipped; a first launch is then offered the tour. */
  async finish(): Promise<void> {
    this.open.set(false);
    this.imported.set(new Set());
    if (this.firstLaunch) {
      this.firstLaunch = false;
      this.tour.offer();
    }
    if (inDesktopHost()) {
      await OnboardingService.Complete();
    }
  }
}
