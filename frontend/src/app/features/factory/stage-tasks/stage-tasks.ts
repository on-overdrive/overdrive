import { Component, computed, inject } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import { TaskMark } from '../task-mark/task-mark';

/** The tasks of the chosen stage. */
@Component({
  selector: 'app-stage-tasks',
  imports: [TranslatePipe, EmptyState, TaskMark],
  templateUrl: './stage-tasks.html',
  styleUrl: './stage-tasks.css',
})
export class StageTasks {
  protected readonly store = inject(FactoryStore);
  protected readonly contextMenu = inject(ContextMenuStore);
  protected readonly menus = inject(FactoryMenus);
  protected readonly projects = inject(ProjectsStore);
  protected readonly tasks = computed(() =>
    this.store.inWorkflow().filter((entry) => entry.stage.id === this.store.stage()?.id),
  );
}
