import { Component, computed, effect, inject, signal } from '@angular/core';
import type { RemovalRisks } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Deletes the worktree the user picked, from the task header or the context
 * menu. Uncommitted files, and commits the deleted branch would take along,
 * are listed first: deleting them anyway takes holding Shift.
 */
@Component({
  selector: 'app-delete-task-dialog',
  imports: [TranslatePipe, DialogFrame, Icon, KeyboardHint],
  templateUrl: './delete-task-dialog.html',
  styleUrl: './delete-task-dialog.css',
  host: {
    '(document:keydown)': 'trackShift($event)',
    '(document:keyup)': 'trackShift($event)',
    '(window:blur)': 'shiftHeld.set(false)',
  },
})
export class DeleteTaskDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  protected readonly task = computed(() =>
    this.tasks.tasks().find((task) => task.id === this.selection.taskIdForDeletion()),
  );
  protected readonly deleteBranch = signal(true);
  protected readonly refusal = signal('');
  /** A program held the worktree: trying again is enough once it is closed. */
  protected readonly inUse = signal(false);
  protected readonly busy = signal(false);
  protected readonly shiftHeld = signal(false);
  /** What would be lost; undefined while it is being read. */
  protected readonly risks = signal<RemovalRisks | undefined>(undefined);

  protected readonly moreFiles = computed(() => {
    const risks = this.risks();
    return risks ? risks.uncommittedFiles - (risks.firstUncommittedFiles ?? []).length : 0;
  });
  protected readonly lostCommits = computed(() => this.risks()?.lostCommits ?? 0);
  protected readonly unpushedCommits = computed(() => this.risks()?.unpushedCommits ?? 0);
  protected readonly losesCommits = computed(() => this.deleteBranch() && this.lostCommits() > 0);
  protected readonly atRisk = computed(
    () =>
      (this.risks()?.uncommittedFiles ?? 0) > 0 ||
      this.losesCommits() ||
      (this.refusal() !== '' && !this.inUse()),
  );
  protected readonly canDelete = computed(
    () => !this.busy() && this.risks() !== undefined && (!this.atRisk() || this.shiftHeld()),
  );

  constructor() {
    const taskId = computed(() => this.task()?.id);
    effect(() => {
      const id = taskId();
      this.risks.set(undefined);
      if (id && inDesktopHost()) {
        void this.tasks
          .deletionRisks(id)
          .then((risks) => this.risks.set(risks))
          .catch(() => this.risks.set(emptyRisks()));
      } else if (id) {
        this.risks.set(emptyRisks());
      }
    });
  }

  protected trackShift(event: KeyboardEvent): void {
    this.shiftHeld.set(event.shiftKey);
  }

  protected close(): void {
    this.selection.closeDeletion();
  }

  protected async remove(): Promise<void> {
    const task = this.task();
    if (!task || !this.canDelete()) {
      return;
    }
    this.busy.set(true);
    try {
      await this.tasks.remove({
        taskId: task.id,
        deleteBranch: this.deleteBranch(),
        // What is left of a removal under way was accepted already.
        force: this.atRisk() || this.inUse(),
      });
      this.close();
    } catch (error) {
      const failure = readFailure(error);
      this.inUse.set(failure.kind === 'inUse');
      this.refusal.set(failure.message);
    } finally {
      this.busy.set(false);
    }
  }
}

function emptyRisks(): RemovalRisks {
  return {
    uncommittedFiles: 0,
    firstUncommittedFiles: [],
    unpushedCommits: 0,
    lostCommits: 0,
  };
}
