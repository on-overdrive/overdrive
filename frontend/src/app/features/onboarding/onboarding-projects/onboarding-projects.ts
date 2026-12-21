import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import type { Candidate } from '@backend/features/onboarding';
import { ToastStore } from '@core/notifications/toast-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { preselect } from '../candidate-selection';
import { OnboardingStore } from '../onboarding-store';

/** The step of the projects: the folders where agents ran, or one to open. */
@Component({
  selector: 'app-onboarding-projects',
  imports: [TranslatePipe, AgentIcon, Icon],
  templateUrl: './onboarding-projects.html',
  styleUrl: './onboarding-projects.css',
})
export class OnboardingProjects {
  protected readonly store = inject(OnboardingStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly selected = signal<ReadonlySet<string>>(new Set());
  protected readonly withSessions = signal(true);
  protected readonly importing = signal(false);

  /** The folders not added yet, which can still be ticked. */
  protected readonly toImport = computed(() =>
    [...this.selected()].filter((path) => !this.store.imported().has(path)),
  );
  protected readonly resumable = computed(() =>
    this.store
      .candidates()
      .filter((candidate) => this.toImport().includes(candidate.path))
      .reduce((total, candidate) => total + candidate.resumable, 0),
  );

  constructor() {
    // The list ticks its recent repositories once it is read.
    effect(() => {
      const candidates = this.store.candidates();
      untracked(() => this.selected.set(preselect(candidates)));
    });
  }

  protected toggle(candidate: Candidate): void {
    this.selected.update((selected) => {
      const next = new Set(selected);
      if (!next.delete(candidate.path)) {
        next.add(candidate.path);
      }
      return next;
    });
  }

  protected lastActive(candidate: Candidate): string {
    return timeSince(candidate.lastActiveAt, this.i18n.language());
  }

  protected async importSelected(): Promise<void> {
    this.importing.set(true);
    try {
      const outcome = await this.store.importFolders(this.toImport(), this.withSessions());
      if (outcome.projects > 0) {
        this.toasts.show(
          this.i18n.t(addedMessage(outcome.projects, outcome.sessions), {
            projects: outcome.projects,
            sessions: outcome.sessions,
          }),
          'success',
        );
      }
      if (outcome.failures.length > 0) {
        this.toasts.show(
          this.i18n.t('Could not add {folders}', { folders: outcome.failures.join(', ') }),
        );
      }
    } finally {
      this.importing.set(false);
    }
  }

  protected openFolder(): void {
    void this.actions.openFolder();
  }
}

/** The message of an import, in the singular or the plural. */
function addedMessage(projects: number, sessions: number): string {
  const added = projects === 1 ? '1 project added' : '{projects} projects added';
  if (sessions === 0) {
    return added;
  }
  return sessions === 1
    ? `${added}, 1 session to resume`
    : `${added}, {sessions} sessions to resume`;
}
