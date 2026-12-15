import { Component, computed, inject, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import type { RemovalRisks } from '@backend/features/tasks';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar';
import { timeSince } from '@shared/time-since';
import { mergedAt } from './stale-worktrees';
import { StaleWorktreesStore } from './stale-worktrees-store';

/** Whether deleting a worktree loses work: changes not committed, commits nowhere else. */
function atRisk(risks: RemovalRisks | undefined): boolean {
  return !!risks && (risks.uncommittedFiles > 0 || risks.lostCommits > 0);
}

/**
 * Offers to delete the worktrees merged more than a day ago, with their
 * branch. Those that would lose work are left unticked, and said why.
 */
@Component({
  selector: 'app-stale-worktrees-dialog',
  imports: [TranslatePipe, DialogFrame, ProjectAvatar],
  template: `
    @if (store.stale().length > 0) {
      <app-dialog-frame title="Stale worktrees" (closed)="store.close()">
        <p class="hint">
          {{ 'Their pull request was merged more than a day ago. Delete them?' | t }}
        </p>
        <ul>
          @for (task of store.stale(); track task.id) {
            @if (projects.find(task.projectId); as project) {
              <li>
                <label>
                  <input
                    type="checkbox"
                    [checked]="isSelected(task)"
                    [disabled]="deleting()"
                    (change)="toggle(task, $any($event.target).checked)"
                  />
                  <app-project-avatar
                    [name]="project.name"
                    [color]="project.avatarColor"
                    [letter]="project.avatarLetter"
                    [size]="22"
                  />
                  <span class="text">
                    <span class="title">{{ task.title }}</span>
                    <span class="details"
                      >{{ project.name }} · <span class="monospace">{{ task.branch }}</span> ·
                      {{ 'merged {when}' | t: { when: mergedSince(task) } }}</span
                    >
                    @if (risks()[task.id]; as risks) {
                      @if (risks.uncommittedFiles > 0) {
                        <span class="warning">{{
                          '{count} uncommitted files would be lost'
                            | t: { count: risks.uncommittedFiles }
                        }}</span>
                      }
                      @if (risks.lostCommits > 0) {
                        <span class="warning">{{
                          '{count} commits would be lost' | t: { count: risks.lostCommits }
                        }}</span>
                      }
                    }
                  </span>
                </label>
              </li>
            }
          }
        </ul>
        <ng-container dialog-footer>
          <button type="button" class="button" [disabled]="deleting()" (click)="store.close()">
            {{ 'Keep them' | t }}
          </button>
          <button
            type="button"
            class="button danger"
            [disabled]="selected().length === 0 || deleting()"
            (click)="deleteSelected()"
          >
            {{ 'Delete selected' | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    .hint {
      margin: 0 0 var(--space-4);
      color: var(--color-text-subtle);
    }
    ul {
      margin: 0;
      padding: 0;
      list-style: none;
    }
    label {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4);
      border-radius: var(--radius-md);
      cursor: pointer;
    }
    label:hover,
    label:focus-within {
      background: var(--color-selection);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .title,
    .details {
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .warning {
      color: var(--color-warning);
      font-size: var(--text-xs);
    }
  `,
})
export class StaleWorktreesDialog {
  protected readonly store = inject(StaleWorktreesStore);
  protected readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  /** What deleting each worktree would lose, read when the dialog opens. */
  protected readonly risks = signal<Record<string, RemovalRisks>>({});
  /** Choices the user made; the others follow the risks. */
  private readonly choices = signal<Record<string, boolean>>({});
  protected readonly deleting = signal(false);
  protected readonly selected = computed(() =>
    this.store.stale().filter((task) => this.isSelected(task)),
  );

  constructor() {
    for (const task of this.store.stale()) {
      this.tasks
        .deletionRisks(task.id)
        .then((risks) => this.risks.update((all) => ({ ...all, [task.id]: risks })))
        .catch(() => undefined);
    }
  }

  protected isSelected(task: Task): boolean {
    return this.choices()[task.id] ?? !atRisk(this.risks()[task.id]);
  }

  protected toggle(task: Task, selected: boolean): void {
    this.choices.update((choices) => ({ ...choices, [task.id]: selected }));
  }

  protected mergedSince(task: Task): string {
    const merged = mergedAt(this.reviews.reviewOf(task.id));
    return merged === undefined ? '' : timeSince(merged, this.i18n.language());
  }

  /**
   * Deletes the ticked worktrees and their branch, one after the other. One
   * ticked despite its risks is deleted all the same: the user was told.
   */
  protected async deleteSelected(): Promise<void> {
    this.deleting.set(true);
    let deleted = 0;
    for (const task of this.selected()) {
      try {
        await this.tasks.remove({
          taskId: task.id,
          deleteBranch: true,
          force: atRisk(this.risks()[task.id]),
        });
        deleted++;
      } catch (error) {
        this.toasts.showFailure(error);
      }
    }
    this.deleting.set(false);
    this.store.close();
    if (deleted > 0) {
      this.toasts.show(this.i18n.t('{count} worktrees deleted', { count: deleted }));
    }
  }
}
