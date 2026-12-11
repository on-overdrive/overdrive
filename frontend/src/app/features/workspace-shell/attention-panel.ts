import { Component, inject, output } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { BotAvatar } from '@shared/bot-avatar';
import { ProjectAvatar } from '@shared/project-avatar';
import { StatusDot } from '@shared/status-dot';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The tasks waiting for the user, above the status bar. */
@Component({
  selector: 'app-attention-panel',
  imports: [TranslatePipe, ProjectAvatar, StatusDot, BotAvatar],
  host: { '(document:keydown.escape)': 'closed.emit()' },
  template: `
    <div class="backdrop" (click)="closed.emit()"></div>
    <section class="panel" role="dialog" [attr.aria-label]="'Tasks that need you' | t">
      <header>{{ 'Tasks that need you' | t }}</header>
      <ul>
        @for (task of tasks.needingAttention(); track task.id) {
          @if (bots.botOfTask(task.id); as bot) {
            <li>
              <button type="button" (click)="openBot(bot.id)">
                <app-bot-avatar
                  [avatar]="bot.avatar"
                  [name]="bot.name"
                  [mood]="bots.moodOf(bot)"
                  [size]="22"
                />
                <span class="text">
                  <span class="title">{{ bot.name }}</span>
                  <span class="details"
                    >{{ 'Bot' | t }} · {{ agents.displayName(bot.providerIdentifier) }}</span
                  >
                </span>
                <span class="status" [attr.data-status]="task.status">
                  <app-status-dot [status]="task.status" />
                  {{ label(task) | t }}
                </span>
              </button>
            </li>
          } @else if (projects.find(task.projectId); as project) {
            <li>
              <button type="button" (click)="jump(task)">
                <app-project-avatar
                  [name]="project.name"
                  [color]="project.avatarColor"
                  [letter]="project.avatarLetter"
                  [size]="22"
                />
                <span class="text">
                  <span class="title">{{ task.title }}</span>
                  <span class="details"
                    >{{ project.name }} · {{ agents.displayName(task.providerIdentifier) }}</span
                  >
                </span>
                <span class="status" [attr.data-status]="task.status">
                  <app-status-dot [status]="task.status" />
                  {{ label(task) | t }}
                </span>
              </button>
            </li>
          }
        }
      </ul>
    </section>
  `,
  styleUrl: './attention-panel.css',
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
