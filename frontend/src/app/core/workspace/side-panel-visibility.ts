import { Injectable, computed, inject } from '@angular/core';
import { BotsStore } from './bots-store';
import { PanelsStore } from './panels-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

/** Whether the side panel has a task to show, and whether it is on screen. */
@Injectable({ providedIn: 'root' })
export class SidePanelVisibility {
  private readonly bots = inject(BotsStore);
  private readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);

  /** A bot covers the task, which stays selected behind it. */
  private readonly botOnScreen = computed(
    () => this.bots.enabled() && this.bots.find(this.selection.botId()) !== undefined,
  );

  /** The side panel shows the changes of a task: none without one, nor with a bot. */
  readonly available = computed(
    () => this.tasks.selectedTask() !== undefined && !this.botOnScreen(),
  );

  /** The choice to open it is kept while a bot, the board, the factory or the review covers the task. */
  readonly shown = computed(
    () =>
      this.available() &&
      this.panels.sidePanelOpen() &&
      !this.panels.boardOpen() &&
      !this.panels.factoryOpen() &&
      !this.panels.pluginPage() &&
      !this.panels.reviewOpen(),
  );
}
