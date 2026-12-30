import { Component, computed, inject } from '@angular/core';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SandboxExitCard } from '@shared/sandbox-exit-card/sandbox-exit-card';

/**
 * The oldest command an agent asks to run outside its sandbox that no chat on
 * screen shows, over the window wherever the user is.
 */
@Component({
  selector: 'app-sandbox-exit-prompt',
  imports: [SandboxExitCard, TranslatePipe],
  templateUrl: './sandbox-exit-prompt.html',
  styleUrl: './sandbox-exit-prompt.css',
})
export class SandboxExitPrompt {
  protected readonly store = inject(SandboxExitsStore);
  private readonly tasks = inject(TasksStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly waiting = computed(() =>
    this.store.exits().filter((exit) => !this.store.isShown(exit)),
  );
  protected readonly exit = computed(() => this.waiting()[0]);
  protected readonly count = computed(() => this.waiting().length);

  protected openTask(taskId: string): void {
    const task = this.tasks.tasks().find((candidate) => candidate.id === taskId);
    if (task) {
      void this.actions.jumpTo(task);
    }
  }
}
