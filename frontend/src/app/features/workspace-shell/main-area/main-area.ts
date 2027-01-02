import { Component, computed, effect, inject, untracked } from '@angular/core';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { PluginFrame } from '@features/plugins/plugin-frame';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { PanelsStore } from '@core/workspace/panels-store';
import { Factory } from '@features/factory/factory';
import { ChatRequest } from '@features/chat/chat-request/chat-request';
import { MarkdownText } from '@features/chat/markdown-text/markdown-text';
import { CodeReview } from '@features/code-review/code-review';
import { ReviewCommentsStore } from '@features/code-review/review-comments-store';
import { ChangeRequests } from '@features/factory/change-requests';
import { ApproveButton } from '@features/factory/approve-button/approve-button';
import { PullRequestBoard } from '@features/pull-request-board/pull-request-board';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { TaskView } from '@features/task-view/task-view';
import { BotSettings } from '@features/bots/bot-settings/bot-settings';
import { BotView } from '@features/bots/bot-view/bot-view';
import { SkillsView } from '@features/mcp-servers/skills-view/skills-view';
import { BotsStore } from '@core/workspace/bots-store';
import { FactoryConversations } from '../factory-conversations/factory-conversations';
import { FactoryTaskContext } from '../factory-task-context/factory-task-context';
import { EmptyState } from '@shared/empty-state/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The center of the window: the selected task, or what to do next. */
@Component({
  selector: 'app-main-area',
  imports: [
    ApproveButton,
    TranslatePipe,
    TaskView,
    EmptyState,
    KeyboardHint,
    LoadingIndicator,
    MarkdownText,
    PullRequestBoard,
    ChatRequest,
    CodeReview,
    Factory,
    FactoryConversations,
    FactoryTaskContext,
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
  private readonly changeRequests = inject(ChangeRequests);
  /** What asking for changes does to the task on screen. */
  protected readonly changeRequest = computed(() =>
    this.changeRequests.of(this.tasks.selectedTask()?.id ?? ''),
  );
  protected readonly reviewComments = inject(ReviewCommentsStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly actions = inject(WorkspaceActions);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly plugins = inject(PluginInterfaceStore);
  /** The page of a plugin on screen, while one is open and its plugin enabled. */
  protected readonly pluginPage = computed(() =>
    this.plugins.pages().find((page) => page.key === this.panels.pluginPage()),
  );

  constructor() {
    // The factory covers the sidebar: a task chosen by a notification or a
    // command shows in its place, even the one already selected.
    effect(() => {
      this.selection.choices();
      untracked(() => this.panels.closeFactory());
    });
    // Choosing a task in the sidebar shows it instead of the page.
    effect(() => {
      this.selection.taskId();
      untracked(() => this.panels.closePluginPage());
    });
  }

  protected addProject(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.actions.addProjectItems());
  }
}
