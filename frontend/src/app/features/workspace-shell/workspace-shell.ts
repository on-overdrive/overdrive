import { Component, inject } from '@angular/core';
import { NotificationSounds } from '@core/notifications/notification-sounds';
import { AttentionReporter } from '@core/workspace/attention-reporter';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FetchStore } from '@core/workspace/fetch-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WindowChrome } from '@core/runtime/window-chrome';
import { ThemeLoader } from '@core/theme/theme-loader';
import { CommandPalette } from '@features/command-palette/command-palette';
import { PortsDialog } from '@features/ports/ports-dialog';
import { SchedulesDialog } from '@features/schedules/schedules-dialog';
import { SettingsDialog } from '@features/settings/settings-dialog';
import { SidePanel } from '@features/side-panel/side-panel';
import { NewTaskDialog } from '@features/tasks/new-task-dialog';
import { OpenBranchDialog } from '@features/tasks/open-branch-dialog';
import { NewAgentDialog } from '@features/tasks/new-agent-dialog';
import { TransferDialog } from '@features/tasks/transfer-dialog';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { RunConfigurationDialog } from '@features/project-run/run-configuration-dialog';
import { CloneRepositoryDialog } from '@features/projects/clone-repository-dialog';
import { DeleteTaskDialog } from '@features/task-view/delete-task-dialog';
import { UpdateDialog } from '@features/updates/update-dialog';
import { UpdateStore } from '@core/updates/update-store';
import { ProjectAvatarDialog } from '@features/projects/project-avatar-dialog';
import { OnboardingDialog } from '@features/onboarding/onboarding-dialog';
import { OnboardingStore } from '@features/onboarding/onboarding-store';
import type { NotificationOpenedEvent } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ContextMenu } from './context-menu';
import { ResizeHandle } from '@shared/resize-handle';
import { GlobalRunsPanel } from '@features/scripts/global-runs-panel';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { ScriptRunner } from '@features/scripts/script-runner';
import { ConfirmationDialog } from './confirmation-dialog';
import { PromptDialog } from './prompt-dialog';
import { MainArea } from './main-area';
import { Sidebar } from './sidebar';
import { StatusBar } from './status-bar';
import { SSHAccessPrompt } from './ssh-access-prompt';
import { TitleBar } from './title-bar';
import { ToastStack } from './toast-stack';
import { WorkspaceCommands } from './workspace-commands';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The window: bars, sidebar, task area, side panel and overlays. */
@Component({
  selector: 'app-workspace-shell',
  imports: [
    TranslatePipe,
    TitleBar,
    Sidebar,
    MainArea,
    SidePanel,
    StatusBar,
    SSHAccessPrompt,
    NewTaskDialog,
    RunConfigurationDialog,
    OpenBranchDialog,
    CommandPalette,
    SettingsDialog,
    SchedulesDialog,
    PortsDialog,
    ConfirmationDialog,
    PromptDialog,
    GlobalRunsPanel,
    ToastStack,
    ResizeHandle,
    NewAgentDialog,
    TransferDialog,
    CloneRepositoryDialog,
    ContextMenu,
    DeleteTaskDialog,
    ProjectAvatarDialog,
    UpdateDialog,
    OnboardingDialog,
  ],
  templateUrl: './workspace-shell.html',
  styleUrl: './workspace-shell.css',
  host: {
    '[class.with-side-panel]': 'showSidePanel()',
    '[class.with-scripts-panel]': 'globalRuns.open()',
    '[style.--sidebar-width.px]': 'panels.sidebarWidth()',
    '[style.--side-panel-width.px]': 'panels.sidePanelWidth()',
    '[style.--scripts-panel-preferred-height.px]': 'panels.scriptsPanelHeight()',
  },
})
export class WorkspaceShell {
  protected readonly panels = inject(PanelsStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly globalRuns = inject(GlobalRunsStore);
  protected readonly projectRuns = inject(ProjectRunStore);
  protected readonly updates = inject(UpdateStore);
  protected readonly onboarding = inject(OnboardingStore);
  private readonly tasks = inject(TasksStore);

  constructor() {
    inject(ThemeLoader);
    inject(WindowChrome);
    inject(AttentionReporter);
    inject(NotificationSounds);
    // Fetches the remotes every few minutes from launch.
    inject(FetchStore);
    this.updates.start();
    inject(WorkspaceCommands).register();
    void this.onboarding.start();

    // A click on a notification goes to the agent that raised it.
    const actions = inject(WorkspaceActions);
    const scriptRunner = inject(ScriptRunner);
    onRuntimeEvent<NotificationOpenedEvent>('notification:opened', (event) => {
      if (event.pullRequestUrl) {
        this.panels.openBoard();
        return;
      }
      if (event.terminalId) {
        scriptRunner.showRun(event.taskId, event.terminalId, 'Script');
        return;
      }
      const task = this.tasks.tasks().find((candidate) => candidate.id === event.taskId);
      if (task) {
        void actions.jumpTo(task);
      }
    });
  }

  protected showSidePanel(): boolean {
    return (
      this.panels.sidePanelOpen() &&
      !this.panels.boardOpen() &&
      this.tasks.selectedTask() !== undefined
    );
  }
}
