import { Component, computed, inject, input, type OnInit } from '@angular/core';
import type { Project } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectChecksStore } from '@features/project-run/project-checks-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';

/** The command that checks the work done in a project, changed in place: that of its run settings. */
@Component({
  selector: 'app-checks-command',
  imports: [ProjectAvatar, TranslatePipe],
  templateUrl: './checks-command.html',
  styleUrl: './checks-command.css',
})
export class ChecksCommand implements OnInit {
  private readonly checks = inject(ProjectChecksStore);
  private readonly runs = inject(ProjectRunStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  readonly project = input.required<Project>();

  /** Empty without a command, undefined until it is read. */
  protected readonly command = computed(() => this.checks.commandOf(this.project().id));
  /** Whether nothing is checked, which is known only once it is read. */
  protected readonly none = computed(() => this.command() === '');
  protected readonly fieldId = computed(() => `checks-of-${this.project().id}`);

  async ngOnInit(): Promise<void> {
    try {
      await this.checks.load(this.project().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async save(field: HTMLInputElement): Promise<void> {
    try {
      await this.checks.save(this.project().id, field.value);
    } catch (error) {
      this.toasts.showFailure(error);
    }
    // What is kept: without the spaces around it, or the previous one after a failure.
    field.value = this.command() ?? '';
  }

  protected openSettings(): void {
    const workspace = this.tasks.mainOf(this.project().id);
    if (workspace) {
      this.runs.configureChecks(workspace);
    }
  }
}
