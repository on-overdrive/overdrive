import { Component, computed, effect, inject, signal } from '@angular/core';
import { Service as ContextsService } from '@backend/features/contexts';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { PinnedFileList } from './pinned-file-list';

/**
 * The context of the task on screen: the issue, notes and pinned files the
 * agent receives with the profile when it starts or resumes.
 */
@Component({
  selector: 'app-context-panel',
  imports: [PinnedFileList],
  templateUrl: './context-panel.html',
  styleUrl: './context-panel.css',
})
export class ContextPanel {
  private readonly tasks = inject(TasksStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly toasts = inject(ToastStore);

  protected readonly issueDescription = signal('');
  protected readonly notes = signal('');
  protected readonly pinnedFiles = signal<string[]>([]);
  protected readonly dirty = signal(false);
  protected readonly profileName = computed(() => {
    const identifier = this.tasks.selectedTask()?.contextProfileIdentifier;
    return (
      this.profiles.profiles().find((profile) => profile.identifier === identifier)?.name ?? 'None'
    );
  });

  constructor() {
    effect(() => {
      const taskId = this.tasks.selectedTask()?.id;
      if (taskId && inDesktopHost()) {
        void ContextsService.TaskContext(taskId).then((taskContext) => {
          this.issueDescription.set(taskContext.issueDescription);
          this.notes.set(taskContext.notes);
          this.pinnedFiles.set(taskContext.pinnedFiles ?? []);
          this.dirty.set(false);
        });
      }
    });
  }

  protected edit(apply: () => void): void {
    apply();
    this.dirty.set(true);
  }

  protected async save(): Promise<void> {
    const taskId = this.tasks.selectedTask()?.id;
    if (!taskId) {
      return;
    }
    try {
      await ContextsService.SaveTaskContext({
        taskId,
        issueDescription: this.issueDescription(),
        notes: this.notes(),
        pinnedFiles: this.pinnedFiles(),
      });
      this.dirty.set(false);
      this.toasts.show('Context saved; the agent reads it when it starts or resumes', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
