import { Component, computed, effect, inject, untracked } from '@angular/core';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { PluginFrame } from '@features/plugins/plugin-frame';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { PanelsStore } from '@core/workspace/panels-store';
import { CodeReview } from '@features/code-review/code-review';
import { PullRequestBoard } from '@features/pull-request-board/pull-request-board';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { TaskView } from '@features/task-view/task-view';
import { BotSettings } from '@features/bots/bot-settings';
import { BotView } from '@features/bots/bot-view';
import { SkillsView } from '@features/mcp-servers/skills-view';
import { BotsStore } from '@core/workspace/bots-store';
import { EmptyState } from '@shared/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint';
import { LoadingIndicator } from '@shared/loading-indicator';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The center of the window: the selected task, or what to do next. */
@Component({
  selector: 'app-main-area',
  imports: [
    TranslatePipe,
    TaskView,
    EmptyState,
    KeyboardHint,
    LoadingIndicator,
    PullRequestBoard,
    CodeReview,
    BotView,
    BotSettings,
    SkillsView,
    PluginFrame,
  ],
  template: `
    @if (pluginPage(); as page) {
      @for (source of [page]; track source.key + source.url) {
        <app-plugin-frame class="plugin-page" [source]="source" />
      }
    } @else if (panels.boardOpen() && pullRequests.available()) {
      <app-pull-request-board />
    } @else if (bots.enabled() && selection.botIdForEditing() !== undefined) {
      <!-- One screen per bot: its draft starts again for another. -->
      @for (botId of [selection.botIdForEditing()]; track botId) {
        <app-bot-settings />
      }
    } @else if (bots.enabled() && selection.skillsOpen()) {
      <app-skills-view />
    } @else if (bots.enabled() && bots.find(selection.botId())) {
      <!-- On idle, the bot waited for the busy window to rest before it showed. -->
      @defer (on immediate) {
        <app-bot-view />
      } @placeholder {
        <app-loading-indicator />
      }
    } @else if (panels.reviewOpen() && tasks.selectedTask()?.worktreePath) {
      <app-code-review />
    } @else if (tasks.selectedTask(); as task) {
      <!-- One view per task: its terminals belong to it alone. -->
      @for (taskId of [task.id]; track taskId) {
        <app-task-view [task]="task" />
      }
    } @else {
      <div class="panel">
        @if (projects.projects().length > 0) {
          <app-empty-state
            icon="terminal"
            title="Pick a task or start one"
            description="Each task runs an agent in its own worktree and branch"
          >
            <button
              type="button"
              class="button primary"
              (click)="actions.newTask(projects.projects()[0])"
            >
              {{ 'New task' | t }} <app-keyboard-hint shortcut="Mod+N" />
            </button>
          </app-empty-state>
        } @else {
          <app-empty-state
            icon="folder"
            title="Welcome to overdrive"
            description="Add a git repository from the sidebar, then start tasks: each one runs an agent in its own worktree"
          />
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      min-width: 0;
      min-height: 0;
      background: var(--color-window);
    }
    :host > * {
      flex: 1;
      min-width: 0;
    }
    .plugin-page {
      margin: 0 var(--space-3) var(--space-3);
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-background);
    }
    /* Without a task, the message sits on a surface like the terminals. */
    .panel {
      display: flex;
      margin: 0 var(--space-3) var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
  `,
})
export class MainArea {
  protected readonly tasks = inject(TasksStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly bots = inject(BotsStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly actions = inject(WorkspaceActions);
  private readonly plugins = inject(PluginInterfaceStore);
  /** The page of a plugin on screen, while one is open and its plugin enabled. */
  protected readonly pluginPage = computed(() =>
    this.plugins.pages().find((page) => page.key === this.panels.pluginPage()),
  );

  constructor() {
    // Choosing a task in the sidebar shows it instead of the page.
    effect(() => {
      this.selection.taskId();
      untracked(() => this.panels.closePluginPage());
    });
  }
}
