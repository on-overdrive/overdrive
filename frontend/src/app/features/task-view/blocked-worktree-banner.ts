import { Component, effect, inject, input, signal } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import type { BlockingWorktree } from '@backend/features/tasks';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Tells when the worktree of a task could not be created because another
 * worktree holds its branch, as one a deleted task or another tool left, and
 * offers to work in that worktree or to remove it.
 */
@Component({
  selector: 'app-blocked-worktree-banner',
  imports: [TranslatePipe],
  template: `
    @if (blocking(); as blocking) {
      <span class="message">
        {{
          '{branch} is checked out in {path}' | t: { branch: task().branch, path: blocking.path }
        }}
      </span>
      <button type="button" class="button primary" [disabled]="busy()" (click)="reopen()">
        {{ (blocking.taskId ? 'Open the task working there' : 'Reopen the worktree') | t }}
      </button>
      @if (!blocking.taskId) {
        <button type="button" class="button" [disabled]="busy()" (click)="remove(blocking)">
          {{ 'Remove the worktree' | t }}
        </button>
      }
    }
  `,
  styles: `
    :host:has(.message) {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-3) var(--space-6);
      border-bottom: 1px solid var(--color-border);
      font-size: var(--text-sm);
    }
    .message {
      flex: 1;
      overflow-wrap: anywhere;
    }
  `,
})
export class BlockedWorktreeBanner {
  readonly task = input.required<Task>();
  private readonly tasks = inject(TasksStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly blocking = signal<BlockingWorktree | null>(null);
  protected readonly busy = signal(false);

  constructor() {
    effect(() => {
      const task = this.task();
      this.blocking.set(null);
      if (task.status === TaskStatus.TaskStatusFailed && !task.worktreePath && task.branch) {
        void this.check(task.id);
      }
    });
  }

  private async check(taskId: string): Promise<void> {
    try {
      const blocking = await this.tasks.blockingWorktree(taskId);
      if (taskId === this.task().id) {
        this.blocking.set(blocking);
      }
    } catch {
      this.blocking.set(null);
    }
  }

  protected async reopen(): Promise<void> {
    await this.run(() => this.tasks.reopenWorktree(this.task().id));
  }

  protected async remove(blocking: BlockingWorktree): Promise<void> {
    const losesChanges = blocking.risks.uncommittedFiles > 0;
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Remove the worktree?'),
      message: losesChanges
        ? this.i18n.t(
            '{path} has {count} uncommitted files: they will be lost. The branch stays, and this task checks it out again.',
            { path: blocking.path, count: blocking.risks.uncommittedFiles },
          )
        : this.i18n.t('{path} goes. The branch stays, and this task checks it out again.', {
            path: blocking.path,
          }),
      confirmLabel: 'Remove',
      tone: 'danger',
    });
    if (confirmed) {
      await this.run(() => this.tasks.removeBlockingWorktree(this.task().id, losesChanges));
    }
  }

  private async run(action: () => Promise<void>): Promise<void> {
    this.busy.set(true);
    try {
      await action();
      this.blocking.set(null);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }
}
