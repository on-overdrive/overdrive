import { Component, inject, input, output, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { readFailure } from '@core/runtime/failure';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame';

/**
 * Deletes a task and its worktree. When git refuses because of uncommitted
 * changes or unmerged commits, it explains why and offers to force.
 */
@Component({
  selector: 'app-delete-task-dialog',
  imports: [DialogFrame],
  template: `
    <app-dialog-frame
      [title]="'Delete ' + task().title + '?'"
      [width]="460"
      (closed)="closed.emit()"
    >
      <p class="muted">
        The worktree at <span class="monospace">{{ task().worktreePath }}</span> is removed.
      </p>
      <label class="checkbox">
        <input
          type="checkbox"
          [checked]="deleteBranch()"
          (change)="deleteBranch.set($any($event.target).checked)"
        />
        Also delete the branch <span class="monospace">{{ task().branch }}</span>
      </label>
      @if (refusal()) {
        <p class="refusal">{{ refusal() }}</p>
      }
      <ng-container dialog-footer>
        <button type="button" class="button" (click)="closed.emit()">Cancel</button>
        <button type="button" class="button danger" [disabled]="busy()" (click)="remove()">
          {{ refusal() ? 'Delete anyway' : 'Delete' }}
        </button>
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    p {
      margin: 0;
    }
    .checkbox {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .refusal {
      padding: var(--space-4) var(--space-5);
      border-radius: var(--radius-md);
      background: color-mix(in srgb, var(--color-danger) 12%, transparent);
      color: var(--color-danger);
    }
  `,
})
export class DeleteTaskDialog {
  readonly task = input.required<Task>();
  readonly closed = output<void>();
  private readonly tasks = inject(TasksStore);
  protected readonly deleteBranch = signal(true);
  protected readonly refusal = signal('');
  protected readonly busy = signal(false);

  protected async remove(): Promise<void> {
    this.busy.set(true);
    try {
      await this.tasks.remove({
        taskId: this.task().id,
        deleteBranch: this.deleteBranch(),
        force: this.refusal() !== '',
      });
      this.closed.emit();
    } catch (error) {
      this.refusal.set(readFailure(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}
