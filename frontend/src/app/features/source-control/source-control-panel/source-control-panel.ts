import { Component, inject } from '@angular/core';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { BranchStatus } from '../branch-status/branch-status';
import { ChangeGroup } from '../change-group/change-group';
import { CommitForm } from '../commit-form/commit-form';
import { ReviewCard } from '../review-card/review-card';
import { HiddenSubmodulesNote } from '@shared/diff/hidden-submodules-note/hidden-submodules-note';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Stage, commit and push the changes of the task on screen. */
@Component({
  selector: 'app-source-control-panel',
  imports: [TranslatePipe, BranchStatus, CommitForm, ChangeGroup, HiddenSubmodulesNote, ReviewCard],
  templateUrl: './source-control-panel.html',
  styleUrl: './source-control-panel.css',
})
export class SourceControlPanel {
  protected readonly tasks = inject(TasksStore);
  protected readonly changes = inject(WorktreeChangesStore);
}
