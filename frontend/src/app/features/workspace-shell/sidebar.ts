import { Component, inject } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectGroup } from '@features/projects/project-group';
import { EmptyState } from '@shared/empty-state';
import { IconButton } from '@shared/icon-button';

/** The left column: every project with its tasks. */
@Component({
  selector: 'app-sidebar',
  imports: [ProjectGroup, EmptyState, IconButton],
  templateUrl: './sidebar.html',
  styleUrl: './sidebar.css',
})
export class Sidebar {
  protected readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);

  protected async addProject(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: 'Choose a git repository',
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: 'Add project',
    });
    if (!path || Array.isArray(path)) {
      return;
    }
    try {
      const project = await this.projects.add(path);
      this.toasts.show(`${project.name} added`, 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
