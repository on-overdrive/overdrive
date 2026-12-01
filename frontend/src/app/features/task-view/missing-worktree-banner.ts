import { Component, effect, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Tells when the worktree of the task is gone, as when another tool removed
 * it, and checks its branch out again on request. It looks again when the task
 * changes, when reading its changes fails and when the window comes back.
 */
@Component({
  selector: 'app-missing-worktree-banner',
  imports: [TranslatePipe],
  host: { '(window:focus)': 'check()' },
  template: `
    @if (missing()) {
      <span class="message">
        {{ 'The worktree of this task is gone: another tool may have removed it.' | t }}
      </span>
      <button type="button" class="button primary" [disabled]="restoring()" (click)="restore()">
        {{ (restoring() ? 'Recreating…' : 'Recreate the worktree') | t }}
      </button>
    }
  `,
  styles: `
    :host:has(.message) {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-3) var(--space-6);
      border-bottom: 1px solid var(--color-border);
      background: color-mix(in srgb, var(--color-danger) 10%, transparent);
      font-size: var(--text-sm);
    }
    .message {
      flex: 1;
      color: var(--color-danger);
    }
  `,
})
export class MissingWorktreeBanner {
  readonly task = input.required<Task>();
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly toasts = inject(ToastStore);

  protected readonly missing = signal(false);
  protected readonly restoring = signal(false);

  constructor() {
    effect(() => {
      this.task();
      this.changes.error();
      void this.check();
    });
  }

  protected async check(): Promise<void> {
    const task = this.task();
    try {
      const missing = await this.tasks.worktreeMissing(task.id);
      if (task.id === this.task().id) {
        this.missing.set(missing);
      }
    } catch {
      this.missing.set(false);
    }
  }

  protected async restore(): Promise<void> {
    this.restoring.set(true);
    try {
      await this.tasks.restoreWorktree(this.task().id);
      this.missing.set(false);
      await this.changes.refresh();
      this.toasts.show('Worktree recreated', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.restoring.set(false);
    }
  }
}
