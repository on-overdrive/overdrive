import { Component, inject } from '@angular/core';
import { NotificationSounds } from '@core/notifications/notification-sounds';
import { AttentionReporter } from '@core/workspace/attention-reporter';
import { COMPACT_SIDEBAR_WIDTH, PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { SidePanelVisibility } from '@core/workspace/side-panel-visibility';
import { FetchStore } from '@core/workspace/fetch-store';
import { WindowChrome } from '@core/runtime/window-chrome';
import { FontStore } from '@core/theme/font-store';
import { ThemeLoader } from '@core/theme/theme-loader';
import { PluginHost } from '@core/plugins/plugin-host';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { CommandPalette } from '@features/command-palette/command-palette';
import { PortsDialog } from '@features/ports/ports-dialog/ports-dialog';
import { SettingsDialog } from '@features/settings/settings-dialog/settings-dialog';
import { SidePanel } from '@features/side-panel/side-panel';
import { NewTaskDialog } from '@features/tasks/new-task-dialog/new-task-dialog';
import { OpenBranchDialog } from '@features/tasks/open-branch-dialog/open-branch-dialog';
import { NewAgentDialog } from '@features/tasks/new-agent-dialog/new-agent-dialog';
import { TransferDialog } from '@features/tasks/transfer-dialog/transfer-dialog';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { RunConfigurationDialog } from '@features/project-run/run-configuration-dialog/run-configuration-dialog';
import { CloneRepositoryDialog } from '@features/projects/clone-repository-dialog/clone-repository-dialog';
import { DeleteTaskDialog } from '@features/task-view/delete-task-dialog/delete-task-dialog';
import { UpdateDialog } from '@features/updates/update-dialog/update-dialog';
import { UpdateStore } from '@core/updates/update-store';
import { ProjectAvatarDialog } from '@features/projects/project-avatar-dialog/project-avatar-dialog';
import { ProjectGroupDialog } from '@features/projects/project-group-dialog/project-group-dialog';
import { OnboardingDialog } from '@features/onboarding/onboarding-dialog/onboarding-dialog';
import { OnboardingStore } from '@features/onboarding/onboarding-store';
import { Tour } from '@features/onboarding/tour/tour';
import { TourOffer } from '@features/onboarding/tour-offer/tour-offer';
import { TourStore } from '@features/onboarding/tour-store';
import type { NotificationOpenedEvent } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ApplicationMenu } from './application-menu';
import { ContextMenu } from './context-menu/context-menu';
import { ShortcutPopup } from './shortcut-popup/shortcut-popup';
import { ResizeHandle } from '@shared/resize-handle/resize-handle';
import { GlobalRunsPanel } from '@features/scripts/global-runs-panel/global-runs-panel';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { ConfirmationDialog } from './confirmation-dialog/confirmation-dialog';
import { PromptDialog } from './prompt-dialog/prompt-dialog';
import { MainArea } from './main-area/main-area';
import { CompactSidebar } from './compact-sidebar/compact-sidebar';
import { Sidebar } from './sidebar/sidebar';
import { StatusBar } from './status-bar/status-bar';
import { NotificationTarget } from './notification-target';
import { SandboxExitPrompt } from './sandbox-exit-prompt/sandbox-exit-prompt';
import { SSHAccessPrompt } from './ssh-access-prompt/ssh-access-prompt';
import { PluginBackgroundFrames } from '@features/plugins/plugin-background-frames';
import { PluginPermissionPrompt } from '@features/plugins/plugin-permission-prompt/plugin-permission-prompt';
import { TitleBar } from './title-bar/title-bar';
import { ToastStack } from './toast-stack/toast-stack';
import { WorkspaceCommands } from './workspace-commands';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { JumpBackInPanel } from '@features/jump-back-in/jump-back-in-panel/jump-back-in-panel';
import { JumpBackInStore } from '@features/jump-back-in/jump-back-in-store';
import { StaleWorktreesDialog } from '@features/stale-worktrees/stale-worktrees-dialog/stale-worktrees-dialog';
import { WorktreeHookSetupDialog } from '@features/worktree-hook-setup/worktree-hook-setup-dialog/worktree-hook-setup-dialog';
import { WorktreeHookSetupStore } from '@features/worktree-hook-setup/worktree-hook-setup-store';
import { StaleWorktreesStore } from '@features/stale-worktrees/stale-worktrees-store';
import { StaleBranchesDialog } from '@features/stale-branches/stale-branches-dialog/stale-branches-dialog';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { UsageAlertsStore } from '@features/usage-alerts/usage-alerts-store';
import { MotionStore } from '@core/theme/motion-store';

/** The window: bars, sidebar, task area, side panel and overlays. */
@Component({
  selector: 'app-workspace-shell',
  imports: [
    TranslatePipe,
    TitleBar,
    Sidebar,
    CompactSidebar,
    MainArea,
    SidePanel,
    StatusBar,
    SandboxExitPrompt,
    SSHAccessPrompt,
    PluginBackgroundFrames,
    PluginPermissionPrompt,
    NewTaskDialog,
    RunConfigurationDialog,
    OpenBranchDialog,
    CommandPalette,
    SettingsDialog,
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
    ShortcutPopup,
    DeleteTaskDialog,
    ProjectAvatarDialog,
    ProjectGroupDialog,
    UpdateDialog,
    OnboardingDialog,
    TourOffer,
    Tour,
    JumpBackInPanel,
    StaleWorktreesDialog,
    WorktreeHookSetupDialog,
    StaleBranchesDialog,
  ],
  templateUrl: './workspace-shell.html',
  styleUrl: './workspace-shell.css',
  host: {
    '[class.with-side-panel]': 'sidePanel.shown()',
    '[class.with-scripts-panel]': 'globalRuns.open()',
    '[style.--sidebar-width.px]': 'sidebarWidth()',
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
  protected readonly tour = inject(TourStore);
  protected readonly sidePanel = inject(SidePanelVisibility);
  /** Watches for the user coming back after a long while, from launch. */
  protected readonly jumpBackIn = inject(JumpBackInStore);
  /** Watches for worktrees merged more than a day ago, from launch. */
  protected readonly staleWorktrees = inject(StaleWorktreesStore);
  protected readonly hookSetup = inject(WorktreeHookSetupStore);
  /** Looks for stale branches from launch, when the settings ask for it. */
  protected readonly staleBranches = inject(StaleBranchesStore);

  constructor() {
    inject(ThemeLoader);
    inject(FontStore);
    // Applies the stylesheets, commands and status bar items of plugins, and
    // connects the frames running plugin code.
    inject(PluginInterfaceStore);
    inject(PluginHost);
    inject(WindowChrome);
    inject(AttentionReporter);
    inject(NotificationSounds);
    // Fetches the remotes every few minutes from launch.
    inject(FetchStore);
    // Reads the versions of the agents from launch, and announces their updates.
    inject(AgentUpdatesStore);
    inject(UsageAlertsStore);
    // Sets the motion of the interface from the setting and the system.
    inject(MotionStore);
    this.updates.start();
    inject(WorkspaceCommands).register();
    // Draws the menu bar of macOS from the commands.
    inject(ApplicationMenu);
    void this.onboarding.start();

    // A click on a notification goes to the agent that raised it.
    const target = inject(NotificationTarget);
    onRuntimeEvent<NotificationOpenedEvent>('notification:opened', (event) => target.open(event));
  }

  protected sidebarWidth(): number {
    if (this.panels.factoryOpen()) {
      return 0;
    }
    return this.panels.sidebarCompact() ? COMPACT_SIDEBAR_WIDTH : this.panels.sidebarWidth();
  }
}
