import { Component, inject, output } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { BotPortrait } from '@features/bots/bot-portrait';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { StatusDot } from '@shared/status-dot/status-dot';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The tasks waiting for the user, above the status bar. */
@Component({
  selector: 'app-attention-panel',
  imports: [TranslatePipe, ProjectAvatar, StatusDot, BotPortrait],
  host: { '(document:keydown.escape)': '$event.preventDefault(); closed.emit()' },
  templateUrl: './attention-panel.html',
  styleUrl: '../attention-panel.css',
})
export class AttentionPanel {
  readonly closed = output<void>();
  protected readonly tasks = inject(TasksStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly bots = inject(BotsStore);
  private readonly selection = inject(SelectionStore);
  private readonly actions = inject(WorkspaceActions);

  protected label(task: Task): string {
    return taskStatusLabel(task.status);
  }

  protected openBot(botId: string): void {
    this.closed.emit();
    this.selection.selectBot(botId);
  }

  protected jump(task: Task): void {
    this.closed.emit();
    void this.actions.jumpTo(task);
  }
}
