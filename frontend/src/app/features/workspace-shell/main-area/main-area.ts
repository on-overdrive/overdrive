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
import { BotSettings } from '@features/bots/bot-settings/bot-settings';
import { BotView } from '@features/bots/bot-view/bot-view';
import { SkillsView } from '@features/mcp-servers/skills-view/skills-view';
import { BotsStore } from '@core/workspace/bots-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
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
  templateUrl: './main-area.html',
  styleUrl: './main-area.css',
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
