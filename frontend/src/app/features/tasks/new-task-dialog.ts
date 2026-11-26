import { Component, computed, inject, signal } from '@angular/core';
import type { StartPoint } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ContextProfilePicker } from '@shared/context-profile-picker';
import { DialogFrame } from '@shared/dialog-frame';
import { AgentPicker } from './agent-picker';
import { StartPointPicker } from './start-point-picker';

/** Creates a task: title, agent, start point and context. */
@Component({
  selector: 'app-new-task-dialog',
  imports: [DialogFrame, AgentPicker, StartPointPicker, ContextProfilePicker],
  templateUrl: './new-task-dialog.html',
  styleUrl: './new-task-dialog.css',
})
export class NewTaskDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly profiles = inject(ContextProfilesStore);
  private readonly projects = inject(ProjectsStore);

  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForNewTask() ?? ''),
  );
  protected readonly title = signal('');
  protected readonly providerIdentifier = signal(this.agents.defaultProvider());
  protected readonly startPoint = signal<StartPoint>({ kind: 'base', value: '' });
  protected readonly profileIdentifier = signal('');
  protected readonly issueDescription = signal('');
  protected readonly notes = signal('');
  protected readonly showContext = signal(false);
  protected readonly submitting = signal(false);

  protected readonly canSubmit = computed(
    () =>
      this.title().trim() !== '' &&
      this.providerIdentifier() !== '' &&
      (this.startPoint().kind === 'base' || this.startPoint().value.trim() !== '') &&
      !this.submitting(),
  );

  protected close(): void {
    this.selection.closeNewTask();
  }

  protected async submit(): Promise<void> {
    const project = this.project();
    if (!project || !this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    try {
      await this.tasks.create({
        projectId: project.id,
        title: this.title().trim(),
        providerIdentifier: this.providerIdentifier(),
        contextProfileIdentifier: this.profileIdentifier(),
        startPoint: this.startPoint(),
        branchName: '',
        notes: this.notes(),
        issueDescription: this.issueDescription(),
        pinnedFiles: [],
      });
      this.agents.rememberDefault(this.providerIdentifier());
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.submitting.set(false);
    }
  }
}
