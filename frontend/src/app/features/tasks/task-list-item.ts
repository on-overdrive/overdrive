import { Component, computed, inject, input, output } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { StatusDot } from '@shared/status-dot';
import { taskStatusLabel } from './task-status-label';

/** A task in the sidebar: status, title, branch and agent. */
@Component({
  selector: 'app-task-list-item',
  imports: [StatusDot],
  template: `
    <button
      type="button"
      [class.selected]="selected()"
      [class.attention]="needsAttention()"
      (click)="chosen.emit()"
    >
      <app-status-dot [status]="task().status" [label]="statusLabel()" />
      <span class="text">
        <span class="title">{{ task().title }}</span>
        <span class="details">
          <span class="monospace">{{ task().branch || statusLabel() }}</span>
          · {{ agents.displayName(task().providerIdentifier) }}
        </span>
      </span>
    </button>
  `,
  styles: `
    button {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      width: 100%;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text);
      text-align: left;
      cursor: pointer;
    }
    button:hover {
      background: var(--color-hover);
    }
    button.selected {
      background: var(--color-selection);
    }
    app-status-dot {
      margin-top: 5px;
    }
    .text {
      display: flex;
      flex-direction: column;
      min-width: 0;
    }
    .title,
    .details {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .title {
      color: var(--color-text-strong);
    }
    .attention .title {
      font-weight: 600;
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
})
export class TaskListItem {
  readonly task = input.required<Task>();
  readonly selected = input(false);
  readonly chosen = output<void>();
  protected readonly agents = inject(AgentsStore);
  protected readonly statusLabel = computed(() => taskStatusLabel(this.task().status));
  protected readonly needsAttention = computed(() =>
    [TaskStatus.TaskStatusWaitingForInput, TaskStatus.TaskStatusCompleted].includes(
      this.task().status,
    ),
  );
}
