import { Component, computed, inject, output } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { NewTasks } from '../new-tasks';

/** Creates a task, in a project to choose when there are several, or adds the first project. */
@Component({
  selector: 'app-new-task-button',
  imports: [TranslatePipe, Icon],
  templateUrl: './new-task-button.html',
})
export class NewTaskButton {
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly newTasks = inject(NewTasks);
  /** Asks for the ways to add a project, which another feature knows. */
  readonly projectWanted = output<MouseEvent>();

  protected readonly withoutProject = computed(() => this.newTasks.projects().length === 0);

  protected press(event: MouseEvent): void {
    const projects = this.newTasks.projects();
    if (projects.length === 0) {
      this.projectWanted.emit(event);
    } else if (projects.length === 1) {
      this.newTasks.start(projects[0].id);
    } else {
      this.contextMenu.openBelow(
        event,
        projects.map((project) => ({
          label: project.name,
          icon: 'folder',
          run: () => this.newTasks.start(project.id),
        })),
      );
    }
  }
}
