import { Component, computed, inject, signal } from '@angular/core';
import { readFailure } from '@core/runtime/failure';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame';

/**
 * Deletes the worktree the user picked, from the task header or the context
 * menu. When git refuses because of uncommitted changes or unmerged commits,
 * it explains why and offers to force.
 */
@Component({
  selector: 'app-delete-task-dialog',
  imports: [DialogFrame],
  template: `
    @if (task(); as task) {
      <app-dialog-frame [title]="'Delete ' + task.title + '?'" [width]="460" (closed)="close()">
        <p class="muted">
          The worktree at <span class="monospace">{{ task.worktreePath }}</span> is removed.
        </p>
        <label class="checkbox">
          <input
            type="checkbox"
            class="switch"
            [checked]="deleteBranch()"
            (change)="deleteBranch.set($any($event.target).checked)"
          />
          Also delete the branch <span class="monospace">{{ task.branch }}</span>
        </label>
        @if (refusal()) {
          <p class="refusal">{{ refusal() }}</p>
        }
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">Cancel</button>
          <button type="button" class="button danger" [disabled]="busy()" (click)="remove()">
            {{ busy() ? 'Deleting…' : refusal() ? 'Delete anyway' : 'Delete' }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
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
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  protected readonly task = computed(() =>
    this.tasks.tasks().find((task) => task.id === this.selection.taskIdForDeletion()),
  );
  protected readonly deleteBranch = signal(true);
  protected readonly refusal = signal('');
  protected readonly busy = signal(false);

  protected close(): void {
    this.selection.closeDeletion();
  }

  protected async remove(): Promise<void> {
    const task = this.task();
    if (!task) {
      return;
    }
    this.busy.set(true);
    try {
      await this.tasks.remove({
        taskId: task.id,
        deleteBranch: this.deleteBranch(),
        force: this.refusal() !== '',
      });
      this.close();
    } catch (error) {
      this.refusal.set(readFailure(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}
