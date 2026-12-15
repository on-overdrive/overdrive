import { Component, computed, inject, signal } from '@angular/core';
import { Service as SourceControlService, type StaleBranch } from '@backend/features/sourcecontrol';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { branchKey, branchLabel } from './stale-branches';
import { StaleBranchesStore } from './stale-branches-store';

/**
 * Offers to delete the local and remote branches without a commit for a
 * while, project by project. Only the merged ones are ticked at first: the
 * others would lose commits.
 */
@Component({
  selector: 'app-stale-branches-dialog',
  imports: [TranslatePipe, DialogFrame],
  template: `
    @if (store.count() > 0) {
      <app-dialog-frame title="Stale branches" [width]="560" (closed)="store.close()">
        <p class="hint">
          {{ 'No commit for {days} days. Delete them?' | t: { days: store.days() } }}
        </p>
        @for (project of store.stale(); track project.projectId) {
          <section>
            <h3>{{ projectName(project.projectId) }}</h3>
            <ul>
              @for (branch of project.branches; track label(branch)) {
                <li>
                  <label>
                    <input
                      type="checkbox"
                      [checked]="isSelected(project.projectId, branch)"
                      [disabled]="deleting()"
                      (change)="toggle(project.projectId, branch, $any($event.target).checked)"
                    />
                    <span class="text">
                      <span class="name monospace">{{ label(branch) }}</span>
                      <span class="details"
                        >{{ (branch.remote ? 'Remote' : 'Local') | t }} ·
                        {{ 'last commit {when}' | t: { when: since(branch) } }}</span
                      >
                      @if (!branch.merged) {
                        <span class="warning">{{
                          'Not merged into the base branch: its commits would be lost' | t
                        }}</span>
                      }
                      @if (branch.remote) {
                        <span class="warning">{{
                          'Deleted on {remote} for everyone' | t: { remote: branch.remote }
                        }}</span>
                      }
                    </span>
                  </label>
                </li>
              }
            </ul>
          </section>
        }
        <ng-container dialog-footer>
          <button type="button" class="button" [disabled]="deleting()" (click)="store.close()">
            {{ 'Keep them' | t }}
          </button>
          <button
            type="button"
            class="button danger"
            [disabled]="selectedCount() === 0 || deleting()"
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
    h3 {
      margin: var(--space-4) 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.06em;
      text-transform: uppercase;
    }
    ul {
      margin: 0;
      padding: 0;
      list-style: none;
    }
    label {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      padding: var(--space-3) var(--space-4);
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
    .name {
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
export class StaleBranchesDialog {
  protected readonly store = inject(StaleBranchesStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  /** Choices the user made; the others follow whether the branch is merged. */
  private readonly choices = signal<Record<string, boolean>>({});
  protected readonly deleting = signal(false);
  private readonly selected = computed(() =>
    this.store
      .stale()
      .flatMap(({ projectId, branches }) =>
        branches
          .filter((branch) => this.isSelected(projectId, branch))
          .map((branch) => ({ projectId, branch })),
      ),
  );
  protected readonly selectedCount = computed(() => this.selected().length);

  protected readonly label = branchLabel;

  protected projectName(projectId: string): string {
    return this.projects.find(projectId)?.name ?? '';
  }

  protected since(branch: StaleBranch): string {
    return timeSince(branch.lastCommitAt, this.i18n.language());
  }

  protected isSelected(projectId: string, branch: StaleBranch): boolean {
    return this.choices()[branchKey(projectId, branch)] ?? branch.merged;
  }

  protected toggle(projectId: string, branch: StaleBranch, selected: boolean): void {
    this.choices.update((choices) => ({ ...choices, [branchKey(projectId, branch)]: selected }));
  }

  /** Deletes the ticked branches one after the other; a failure leaves the others going. */
  protected async deleteSelected(): Promise<void> {
    this.deleting.set(true);
    let deleted = 0;
    for (const { projectId, branch } of this.selected()) {
      const project = this.projects.find(projectId);
      if (!project) {
        continue;
      }
      try {
        await SourceControlService.DeleteBranch({
          repositoryPath: project.path,
          name: branch.name,
          remote: branch.remote,
        });
        this.store.forget(projectId, branch);
        deleted++;
      } catch (error) {
        this.toasts.showFailure(error);
      }
    }
    this.deleting.set(false);
    this.store.close();
    if (deleted > 0) {
      this.toasts.show(this.i18n.t('{count} branches deleted', { count: deleted }));
    }
  }
}
