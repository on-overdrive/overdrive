import { Component, inject } from '@angular/core';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { BranchStatus } from './branch-status';
import { ChangeGroup } from './change-group';
import { CommitForm } from './commit-form';
import { ReviewCard } from './review-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Stage, commit and push the changes of the task on screen. */
@Component({
  selector: 'app-source-control-panel',
  imports: [TranslatePipe, BranchStatus, CommitForm, ChangeGroup, ReviewCard],
  template: `
    @if (tasks.selectedTask(); as task) {
      <app-branch-status [worktreePath]="task.worktreePath" />
      @if (task.branch) {
        <app-review-card [task]="task" />
      }
      <app-commit-form [stagedCount]="changes.staged().length" />
      <app-change-group [title]="'Staged' | t" [changes]="changes.staged()" [staged]="true" />
      <app-change-group [title]="'Changes' | t" [changes]="changes.unstaged()" [staged]="false" />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
      height: 100%;
      padding: var(--space-5);
      overflow-y: auto;
    }
    :host > * {
      flex: none;
    }
  `,
})
export class SourceControlPanel {
  protected readonly tasks = inject(TasksStore);
  protected readonly changes = inject(WorktreeChangesStore);
}
