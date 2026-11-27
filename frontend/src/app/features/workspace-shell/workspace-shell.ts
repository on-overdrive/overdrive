import { Component, inject } from '@angular/core';
import { AttentionReporter } from '@core/workspace/attention-reporter';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WindowChrome } from '@core/runtime/window-chrome';
import { ThemeLoader } from '@core/theme/theme-loader';
import { CommandPalette } from '@features/command-palette/command-palette';
import { SettingsDialog } from '@features/settings/settings-dialog';
import { SidePanel } from '@features/side-panel/side-panel';
import { NewTaskDialog } from '@features/tasks/new-task-dialog';
import { NewAgentDialog } from '@features/tasks/new-agent-dialog';
import { CloneRepositoryDialog } from '@features/projects/clone-repository-dialog';
import { DeleteTaskDialog } from '@features/task-view/delete-task-dialog';
import { ProjectAvatarDialog } from '@features/projects/project-avatar-dialog';
import type { NotificationOpenedEvent } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ContextMenu } from './context-menu';
import { ResizeHandle } from '@shared/resize-handle';
import { ConfirmationDialog } from './confirmation-dialog';
import { PromptDialog } from './prompt-dialog';
import { MainArea } from './main-area';
import { Sidebar } from './sidebar';
import { StatusBar } from './status-bar';
import { TitleBar } from './title-bar';
import { ToastStack } from './toast-stack';
import { WorkspaceCommands } from './workspace-commands';

/** The window: bars, sidebar, task area, side panel and overlays. */
@Component({
  selector: 'app-workspace-shell',
  imports: [
    TitleBar,
    Sidebar,
    MainArea,
    SidePanel,
    StatusBar,
    NewTaskDialog,
    CommandPalette,
    SettingsDialog,
    ConfirmationDialog,
    PromptDialog,
    ToastStack,
    ResizeHandle,
    NewAgentDialog,
    CloneRepositoryDialog,
    ContextMenu,
    DeleteTaskDialog,
    ProjectAvatarDialog,
  ],
  templateUrl: './workspace-shell.html',
  styleUrl: './workspace-shell.css',
  host: {
    '[class.with-side-panel]': 'showSidePanel()',
    '[style.--sidebar-width.px]': 'panels.sidebarWidth()',
    '[style.--side-panel-width.px]': 'panels.sidePanelWidth()',
  },
})
export class WorkspaceShell {
  protected readonly panels = inject(PanelsStore);
  protected readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);

  constructor() {
    inject(ThemeLoader);
    inject(WindowChrome);
    inject(AttentionReporter);
    inject(WorkspaceCommands).register();

    // A click on a notification goes to the agent that raised it.
    const actions = inject(WorkspaceActions);
    onRuntimeEvent<NotificationOpenedEvent>('notification:opened', (event) => {
      const task = this.tasks.tasks().find((candidate) => candidate.id === event.taskId);
      if (task) {
        void actions.jumpTo(task);
      }
    });
  }

  protected showSidePanel(): boolean {
    return this.panels.sidePanelOpen() && this.tasks.selectedTask() !== undefined;
  }
}
