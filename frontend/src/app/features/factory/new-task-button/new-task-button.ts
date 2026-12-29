import { Component, computed, inject, output } from '@angular/core';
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
  private readonly newTasks = inject(NewTasks);
  /** Asks for the ways to add a project, which another feature knows. */
  readonly projectWanted = output<MouseEvent>();

  protected readonly withoutProject = computed(() => this.newTasks.projects().length === 0);

  protected press(event: MouseEvent): void {
    if (this.withoutProject()) {
      this.projectWanted.emit(event);
    } else {
      this.newTasks.startFrom(event);
    }
  }
}
