import { Component, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { issueKeyOf } from '@features/tasks/branch-naming';
import { IconButton } from '@shared/icon-button/icon-button';
import { ContextUsage } from '../context-usage/context-usage';
import { IssueDialog } from '../issue-dialog/issue-dialog';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The controls of the task on screen, at the end of its tab bar. */
@Component({
  selector: 'app-task-actions',
  imports: [TranslatePipe, IconButton, ContextUsage, IssueDialog],
  templateUrl: './task-actions.html',
  styleUrl: './task-actions.css',
})
export class TaskActions {
  readonly task = input.required<Task>();
  private readonly trackers = inject(IssueTrackersStore);
  /** The tracker issue of the task, when a tracker is connected. */
  protected readonly issueKey = computed(() =>
    this.trackers.connected() ? issueKeyOf(this.task().title, this.task().branch) : undefined,
  );
  protected readonly selection = inject(SelectionStore);
  protected readonly previewedIssue = signal<string | undefined>(undefined);
}
