import { Component, computed, inject, input, signal } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { issueKeyOf } from '@features/tasks/branch-naming';
import { IconButton } from '@shared/icon-button';
import { ContextUsage } from './context-usage';
import { IssueDialog } from './issue-dialog';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The controls of the task on screen, at the end of its tab bar. */
@Component({
  selector: 'app-task-actions',
  imports: [TranslatePipe, IconButton, ContextUsage, IssueDialog],
  template: `
    <app-context-usage [taskId]="task().id" />
    @if (issueKey(); as key) {
      <button
        type="button"
        class="issue"
        [title]="'Preview {key}' | t: { key }"
        (click)="previewedIssue.set(key)"
      >
        {{ key }}
      </button>
    }
    @if (previewedIssue(); as key) {
      <app-issue-dialog [key]="key" (closed)="previewedIssue.set(undefined)" />
    }
    @if (agentActive()) {
      <app-icon-button icon="stop" label="Stop the agent" (pressed)="stop()" />
    }
    @if (task().kind !== 'main') {
      <app-icon-button
        icon="trash"
        label="Delete the worktree"
        tone="danger"
        (pressed)="selection.openDeletion(task().id)"
      />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    app-context-usage {
      margin-right: var(--space-3);
    }
    .issue {
      margin-right: var(--space-2);
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: var(--color-accent-soft);
      color: var(--color-accent);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 600;
      line-height: 20px;
      cursor: pointer;
    }
    .issue:hover {
      text-decoration: underline;
    }
  `,
})
export class TaskActions {
  readonly task = input.required<Task>();
  private readonly trackers = inject(IssueTrackersStore);
  /** The tracker issue of the task, when a tracker is connected. */
  protected readonly issueKey = computed(() =>
    this.trackers.connected() ? issueKeyOf(this.task().title, this.task().branch) : undefined,
  );
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly previewedIssue = signal<string | undefined>(undefined);

  protected readonly agentActive = computed(() =>
    [
      TaskStatus.TaskStatusRunning,
      TaskStatus.TaskStatusWaitingForInput,
      TaskStatus.TaskStatusCompleted,
    ].includes(this.task().status),
  );

  protected async stop(): Promise<void> {
    try {
      await this.tasks.stop(this.task().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
