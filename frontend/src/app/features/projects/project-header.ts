import { Component, inject, input, output } from '@angular/core';
import type { Project } from '@backend/domain';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';

/** The title row of a project: collapse, add a task, remove the project. */
@Component({
  selector: 'app-project-header',
  imports: [Icon, IconButton],
  template: `
    <button type="button" class="title" [attr.aria-expanded]="expanded()" (click)="toggled.emit()">
      <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      <span class="name">{{ project().name }}</span>
      <span class="branch monospace">{{ project().baseBranch }}</span>
    </button>
    <div class="actions">
      <app-icon-button icon="trash" label="Remove the project" tone="danger" (pressed)="remove()" />
      <app-icon-button icon="plus" label="New task" (pressed)="newTask.emit()" />
    </div>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      padding: 0 var(--space-4) 0 var(--space-4);
    }
    .title {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      height: 28px;
      padding: 0 var(--space-2);
      border: none;
      background: none;
      color: var(--color-text-strong);
      font-weight: 600;
      cursor: pointer;
    }
    .name {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .branch {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    .actions {
      display: flex;
      opacity: 0;
      transition: opacity var(--duration-fast);
    }
    :host:hover .actions,
    :host:focus-within .actions {
      opacity: 1;
    }
  `,
})
export class ProjectHeader {
  readonly project = input.required<Project>();
  readonly expanded = input.required<boolean>();
  readonly taskCount = input(0);
  readonly toggled = output<void>();
  readonly newTask = output<void>();

  private readonly projects = inject(ProjectsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);

  protected async remove(): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: `Remove ${this.project().name}?`,
      message:
        'gouvern-ai forgets the project and its tasks. The repository and the worktrees stay on disk.',
      confirmLabel: 'Remove',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.projects.remove(this.project().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
