import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import type { TaskContext } from '@backend/domain';
import { Service as ContextsService } from '@backend/features/contexts';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { MarkdownText } from '@features/chat/markdown-text/markdown-text';
import { FactoryStore } from '@features/factory/factory-store';
import { TaskDescriptions } from '@features/factory/task-descriptions';
import { IssueDialog } from '@features/task-view/issue-dialog/issue-dialog';
import { issueKeyOf } from '@features/tasks/branch-naming';
import { Autofocus } from '@shared/autofocus';
import { Excerpt } from '@shared/excerpt/excerpt';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * What the chosen task of the factory is about: its Jira or Linear issue, to
 * read in place, and its description, the notes its agent starts with.
 */
@Component({
  selector: 'app-factory-task-context',
  imports: [Autofocus, Excerpt, Icon, IssueDialog, MarkdownText, TranslatePipe],
  templateUrl: './factory-task-context.html',
  styleUrl: './factory-task-context.css',
})
export class FactoryTaskContext {
  private readonly factory = inject(FactoryStore);
  private readonly trackers = inject(IssueTrackersStore);
  private readonly toasts = inject(ToastStore);
  private readonly descriptions = inject(TaskDescriptions);

  private readonly task = computed(() => this.factory.selected()?.task);
  private readonly taskId = computed(() => this.task()?.id ?? '');
  /** Undefined until it is read, so that nothing is saved over it. */
  protected readonly context = signal<TaskContext | undefined>(undefined);
  protected readonly issueKey = computed(() => {
    const task = this.task();
    return task && this.trackers.connected() ? issueKeyOf(task.title, task.branch) : undefined;
  });
  /** The notes, else what is known of an issue no connected tracker shows. */
  protected readonly description = computed(() => {
    const context = this.context();
    return context?.notes.trim() || (this.issueKey() ? '' : (context?.issueDescription ?? ''));
  });
  protected readonly editing = this.descriptions.editing;
  protected readonly previewedIssue = signal('');

  constructor() {
    effect(() => this.descriptions.written.set(!!this.context()?.notes));
    effect(() => {
      const taskId = this.taskId();
      untracked(() => void this.read(taskId));
    });
  }

  protected async save(notes: string): Promise<void> {
    const context = this.context();
    if (!context) {
      return;
    }
    const changed = { ...context, notes: notes.trim() };
    try {
      await ContextsService.SaveTaskContext(changed);
      if (this.taskId() === changed.taskId) {
        this.context.set(changed);
        this.editing.set(false);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async read(taskId: string): Promise<void> {
    this.context.set(undefined);
    this.editing.set(false);
    this.previewedIssue.set('');
    if (!taskId || !inDesktopHost()) {
      return;
    }
    try {
      const context = await ContextsService.TaskContext(taskId);
      if (this.taskId() === taskId) {
        this.context.set({ ...context, taskId });
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
