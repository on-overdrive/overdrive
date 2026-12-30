import { effect, inject, Injectable } from '@angular/core';
import { SplitDirection } from '@backend/domain';
import { onMacOS } from '@core/runtime/desktop-host';
import { openExternalUrl } from '@core/runtime/external-link';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { FontSizeStore } from '@core/theme/font-size-store';
import { ThemeStore } from '@core/theme/theme-store';
import { UpdateStore } from '@core/updates/update-store';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore, type SidebarView } from '@core/workspace/selection-store';
import { SidePanelVisibility } from '@core/workspace/side-panel-visibility';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { StayAwakeStore } from '@features/stay-awake/stay-awake-store';
import { OnboardingStore } from '@features/onboarding/onboarding-store';
import { TourStore } from '@features/onboarding/tour-store';
import { StaleWorktreesStore } from '@features/stale-worktrees/stale-worktrees-store';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { I18nStore } from '@shared/i18n/i18n-store';

const WEBSITE_URL = 'https://on-overdrive.github.io/';
const REPOSITORY_URL = 'https://github.com/on-overdrive/overdrive';

/** Registers the commands of the whole window and their shortcuts. */
@Injectable({ providedIn: 'root' })
export class WorkspaceCommands {
  private readonly registry = inject(CommandRegistry);
  private readonly panels = inject(PanelsStore);
  private readonly tasks = inject(TasksStore);
  private readonly bots = inject(BotsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly sidePanel = inject(SidePanelVisibility);
  private readonly layouts = inject(LayoutsStore);
  private readonly themeStore = inject(ThemeStore);
  private readonly fontSize = inject(FontSizeStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly updates = inject(UpdateStore);
  private readonly pullRequests = inject(PullRequestBoardStore);
  private readonly projectRuns = inject(ProjectRunStore);
  private readonly stayAwake = inject(StayAwakeStore);
  private readonly onboarding = inject(OnboardingStore);
  private readonly tour = inject(TourStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly staleWorktrees = inject(StaleWorktreesStore);
  private readonly staleBranches = inject(StaleBranchesStore);
  private readonly i18n = inject(I18nStore);

  constructor() {
    // The language may change while the window is open.
    effect(() => {
      const { next, previous } = this.paneShortcuts();
      this.registry.changeDefaultShortcut('pane.next', next);
      this.registry.changeDefaultShortcut('pane.previous', previous);
    });
  }

  /**
   * Many keyboards of macOS, such as the French one, need Option to type the
   * brackets, which cannot be a shortcut there. Elsewhere, desktops such as
   * GNOME take Ctrl+Alt+arrows. The arrows point to the pane they go to, also
   * from right to left.
   */
  private paneShortcuts(): { next: string; previous: string } {
    if (!onMacOS()) {
      return { next: 'Mod+]', previous: 'Mod+[' };
    }
    const [left, right] = ['Mod+Alt+ArrowLeft', 'Mod+Alt+ArrowRight'];
    return this.i18n.rightToLeft()
      ? { next: left, previous: right }
      : { next: right, previous: left };
  }

  /** The workspace on screen, or the main workspace of the first project. */
  private targetWorkspace() {
    const firstProject = this.projects.projects()[0];
    return (
      this.tasks.selectedTask() ?? (firstProject ? this.tasks.mainOf(firstProject.id) : undefined)
    );
  }

  /** Without a script run to show, the palette offers the scripts to start one. */
  private toggleScriptsPanel(): void {
    if (this.globalRuns.open()) {
      this.globalRuns.open.set(false);
    } else if (this.globalRuns.visibleRuns().length > 0) {
      this.globalRuns.open.set(true);
    } else {
      this.panels.openPalette('scripts');
    }
  }

  /** Shows a view of the sidebar, compact or not, in place of what covers it. */
  private showSidebarView(view: SidebarView): void {
    this.panels.uncoverSidebar();
    this.selection.changeSidebarView(view);
  }

  register(): void {
    const hasTask = () => this.tasks.selectedTask() !== undefined;
    const hasSidePanel = () => this.sidePanel.available();
    const taskId = () => this.selection.taskId();
    const paneShortcuts = this.paneShortcuts();
    const focusedPane = () => this.layouts.focusedPane()[taskId()] ?? '';

    this.registry.register(
      {
        identifier: 'palette.open',
        title: 'Open the command palette',
        group: 'General',
        icon: 'command',
        shortcut: 'Mod+K',
        run: () => this.panels.openPalette(),
      },
      {
        identifier: 'scripts.run',
        title: 'Run a script',
        group: 'Scripts',
        icon: 'play',
        shortcut: 'Mod+Shift+K',
        run: () => this.panels.openPalette('scripts'),
      },
      {
        identifier: 'scripts.panel',
        title: 'Show or hide the scripts panel',
        group: 'Scripts',
        icon: 'terminal',
        shortcut: 'Mod+J',
        run: () => this.toggleScriptsPanel(),
      },
      {
        identifier: 'scripts.manage',
        title: 'Manage the scripts',
        group: 'Scripts',
        icon: 'edit',
        run: () => this.panels.openSettings('scripts'),
      },
      {
        identifier: 'project.run',
        title: 'Run the project',
        group: 'Scripts',
        icon: 'play',
        available: () => !!this.tasks.selectedTask()?.worktreePath,
        run: () => {
          const task = this.tasks.selectedTask();
          if (task) {
            void this.projectRuns.run(task);
          }
        },
      },
      {
        identifier: 'worktrees.deleteStale',
        title: 'Delete the stale worktrees',
        group: 'General',
        icon: 'trash',
        available: () => this.staleWorktrees.stale().length > 0,
        run: () => this.staleWorktrees.show(),
      },
      {
        identifier: 'branches.deleteStale',
        title: 'Delete the stale branches',
        group: 'General',
        icon: 'trash',
        available: () => this.staleBranches.count() > 0,
        run: () => this.staleBranches.show(),
      },
      {
        identifier: 'general.gettingStarted',
        title: 'Getting started',
        group: 'General',
        icon: 'sparkle',
        run: () => this.onboarding.show(),
      },
      {
        identifier: 'general.tour',
        title: 'Start the tour',
        group: 'General',
        icon: 'sparkle',
        run: () => this.tour.start(),
      },
      {
        identifier: 'power.stayAwake',
        title: 'Keep the computer awake while agents work',
        group: 'Power',
        icon: 'clock',
        available: () => this.stayAwake.state().supported && !this.stayAwake.active(),
        run: () => void this.stayAwake.start(),
      },
      {
        identifier: 'power.letSleep',
        title: 'Let the computer sleep',
        group: 'Power',
        icon: 'moon',
        available: () => this.stayAwake.active(),
        run: () => void this.stayAwake.stop(),
      },
      {
        identifier: 'power.restScreen',
        title: 'Turn the screen off and lock',
        group: 'Power',
        icon: 'monitor',
        available: () => this.stayAwake.state().supported,
        run: () => void this.stayAwake.restScreen(),
      },
      {
        identifier: 'project.configureRun',
        title: 'Configure how the project runs',
        group: 'Scripts',
        icon: 'settings',
        available: () => !!this.tasks.selectedTask()?.worktreePath,
        run: () => {
          const task = this.tasks.selectedTask();
          if (task) {
            this.projectRuns.configure(task);
          }
        },
      },
      {
        identifier: 'pullRequests.board',
        title: 'Show the pull requests',
        group: 'General',
        icon: 'pullRequest',
        shortcut: 'Mod+Shift+P',
        available: () => this.pullRequests.available(),
        run: () => this.panels.toggleBoard(),
      },
      {
        identifier: 'factory.open',
        title: 'Show the factory',
        group: 'General',
        icon: 'factory',
        shortcut: 'Mod+Alt+F',
        available: () => this.panels.factoryEnabled(),
        run: () => this.panels.toggleFactory(),
      },
      {
        identifier: 'pullRequests.refresh',
        title: 'Read the pull requests again',
        group: 'General',
        icon: 'refresh',
        shortcut: 'F5',
        available: () => this.panels.boardOpen() && this.pullRequests.connected(),
        run: () => void this.pullRequests.load(),
      },
      {
        identifier: 'search.open',
        title: 'Search in the workspace',
        group: 'General',
        icon: 'search',
        shortcut: 'Mod+Shift+F',
        available: () => this.tasks.selectedTask() !== undefined,
        run: () => {
          this.panels.showSidePanel('search');
          this.panels.searchFocusRequest.update((request) => request + 1);
        },
      },
      {
        identifier: 'file.find',
        title: 'Find a file by its name',
        group: 'General',
        icon: 'file',
        shortcut: 'Mod+Shift+N',
        available: () => this.tasks.selectedTask() !== undefined,
        run: () => this.panels.openPalette('files'),
      },
      {
        identifier: 'review.open',
        title: 'Review the changes of the task',
        group: 'Tasks',
        icon: 'review',
        shortcut: 'Mod+Shift+R',
        available: () => {
          const task = this.tasks.selectedTask();
          return !!task?.worktreePath && !!this.projects.find(task.projectId)?.gitRepository;
        },
        run: () => this.panels.toggleReview(),
      },
      {
        identifier: 'schedules.open',
        title: 'Scheduled tasks',
        group: 'Tasks',
        icon: 'clock',
        run: () => this.panels.openSettings('schedules'),
      },
      {
        identifier: 'ports.open',
        title: 'Listening ports',
        group: 'General',
        icon: 'terminal',
        run: () => this.panels.portsOpen.set(true),
      },
      {
        identifier: 'settings.open',
        title: 'Open the settings',
        group: 'General',
        icon: 'settings',
        shortcut: 'Mod+,',
        run: () => this.panels.openSettings(),
      },
      {
        identifier: 'settings.shortcuts',
        title: 'Keyboard shortcuts',
        group: 'General',
        icon: 'command',
        run: () => this.panels.openSettings('keyboardShortcuts'),
      },
      {
        identifier: 'help.website',
        title: 'Overdrive website',
        group: 'General',
        icon: 'external',
        run: () => void openExternalUrl(WEBSITE_URL),
      },
      {
        identifier: 'help.releases',
        title: 'Release notes',
        group: 'General',
        icon: 'external',
        run: () => void openExternalUrl(`${REPOSITORY_URL}/releases`),
      },
      {
        identifier: 'help.reportIssue',
        title: 'Report an issue',
        group: 'General',
        icon: 'external',
        run: () => void openExternalUrl(`${REPOSITORY_URL}/issues/new`),
      },
      {
        identifier: 'updates.check',
        title: 'Check for updates',
        group: 'General',
        icon: 'refresh',
        run: () => void this.updates.check(),
      },
      {
        identifier: 'appearance.cycle',
        title: 'Switch light, dark or system appearance',
        group: 'General',
        icon: 'sun',
        run: () => this.themeStore.cyclePreference(),
      },
      {
        identifier: 'appearance.increaseFontSize',
        title: 'Increase the font size',
        group: 'General',
        icon: 'plus',
        shortcut: 'Mod+=',
        run: () => this.fontSize.increase(),
      },
      {
        identifier: 'appearance.decreaseFontSize',
        title: 'Decrease the font size',
        group: 'General',
        icon: 'minus',
        shortcut: 'Mod+-',
        run: () => this.fontSize.decrease(),
      },
      {
        identifier: 'task.new',
        title: 'New worktree',
        group: 'Tasks',
        icon: 'branch',
        shortcut: 'Mod+Alt+N',
        available: () => this.projects.projects().length > 0,
        run: () => {
          const project =
            this.projects.find(this.tasks.selectedTask()?.projectId ?? '') ??
            this.projects.projects()[0];
          this.actions.newTask(project);
        },
      },
      {
        identifier: 'workspace.newTerminal',
        title: 'New terminal',
        group: 'Terminals',
        icon: 'terminal',
        shortcut: 'Mod+T',
        available: () => this.targetWorkspace() !== undefined,
        run: () => void this.actions.newTerminal(this.targetWorkspace()!),
      },
      {
        identifier: 'workspace.newAgent',
        title: 'New agent',
        group: 'Agent',
        icon: 'agent',
        shortcut: 'Mod+N',
        available: () => this.targetWorkspace() !== undefined,
        run: () => this.actions.newAgent(this.targetWorkspace()!),
      },
      {
        identifier: 'project.open',
        title: 'Open a folder as a project',
        group: 'Projects',
        icon: 'folder',
        run: () => void this.actions.openFolder(),
      },
      {
        identifier: 'project.clone',
        title: 'Clone a repository',
        group: 'Projects',
        icon: 'branch',
        run: () => this.selection.cloneOpen.set(true),
      },
      {
        identifier: 'task.next',
        title: 'Next task',
        group: 'Tasks',
        shortcut: onMacOS() ? 'Mod+Alt+ArrowDown' : 'Mod+Shift+]',
        run: () => this.actions.selectSiblingTask(1),
      },
      {
        identifier: 'task.previous',
        title: 'Previous task',
        group: 'Tasks',
        shortcut: onMacOS() ? 'Mod+Alt+ArrowUp' : 'Mod+Shift+[',
        run: () => this.actions.selectSiblingTask(-1),
      },
      {
        identifier: 'tab.next',
        title: 'Next open tab',
        group: 'Tasks',
        shortcut: 'Control+Tab',
        run: () => void this.actions.cycleTabs(1),
      },
      {
        identifier: 'tab.previous',
        title: 'Previous open tab',
        group: 'Tasks',
        shortcut: 'Control+Shift+Tab',
        run: () => void this.actions.cycleTabs(-1),
      },
      {
        identifier: 'task.resume',
        title: 'Resume the agent',
        group: 'Agent',
        icon: 'resume',
        available: hasTask,
        run: () => void this.tasks.resume(taskId()),
      },
      {
        identifier: 'task.stop',
        title: 'Stop the agent',
        group: 'Agent',
        icon: 'stop',
        available: hasTask,
        run: () => void this.tasks.stop(taskId()),
      },
      {
        identifier: 'pane.splitRight',
        title: 'Split the terminal right',
        group: 'Terminals',
        icon: 'splitRight',
        shortcut: 'Mod+D',
        available: hasTask,
        run: () =>
          this.layouts.split(taskId(), focusedPane(), SplitDirection.SplitDirectionHorizontal),
      },
      {
        identifier: 'pane.splitDown',
        title: 'Split the terminal down',
        group: 'Terminals',
        icon: 'splitDown',
        shortcut: 'Mod+Shift+D',
        available: hasTask,
        run: () =>
          this.layouts.split(taskId(), focusedPane(), SplitDirection.SplitDirectionVertical),
      },
      {
        identifier: 'pane.next',
        title: 'Focus the next terminal',
        group: 'Terminals',
        shortcut: paneShortcuts.next,
        available: hasTask,
        run: () => this.layouts.focusSibling(taskId(), 1),
      },
      {
        identifier: 'pane.previous',
        title: 'Focus the previous terminal',
        group: 'Terminals',
        shortcut: paneShortcuts.previous,
        available: hasTask,
        run: () => this.layouts.focusSibling(taskId(), -1),
      },
      {
        identifier: 'sidebar.compact',
        title: 'Toggle the compact sidebar',
        group: 'Panels',
        icon: 'sidebar',
        shortcut: 'Mod+Shift+B',
        run: () => this.panels.toggleCompactSidebar(),
      },
      {
        identifier: 'sidebar.projects',
        title: 'Show the projects',
        group: 'Panels',
        icon: 'folder',
        shortcut: 'Mod+Alt+P',
        run: () => this.showSidebarView('projects'),
      },
      {
        identifier: 'sidebar.branches',
        title: 'Show the branches',
        group: 'Panels',
        icon: 'branch',
        shortcut: 'Mod+Alt+B',
        run: () => this.showSidebarView('branches'),
      },
      {
        identifier: 'sidebar.bots',
        title: 'Show the bots',
        group: 'Panels',
        icon: 'bot',
        shortcut: 'Mod+Alt+O',
        available: () => this.bots.enabled(),
        run: () => this.showSidebarView('bots'),
      },
      {
        identifier: 'panel.toggle',
        title: 'Toggle the side panel',
        group: 'Panels',
        icon: 'diff',
        shortcut: 'Mod+B',
        available: hasSidePanel,
        run: () => this.panels.toggleSidePanel(),
      },
      {
        identifier: 'panel.changes',
        title: 'Show the changes',
        group: 'Panels',
        icon: 'diff',
        shortcut: 'Mod+Shift+G',
        available: hasSidePanel,
        run: () => this.panels.showSidePanel('changes'),
      },
      {
        identifier: 'panel.commit',
        title: 'Commit the staged changes',
        group: 'Panels',
        icon: 'check',
        available: hasSidePanel,
        run: () => this.panels.showSidePanel('commit'),
      },
      {
        identifier: 'panel.graph',
        title: 'Show the git graph',
        group: 'Panels',
        icon: 'branch',
        available: hasSidePanel,
        run: () => this.panels.showSidePanel('graph'),
      },
      {
        identifier: 'panel.sessions',
        title: 'Show the agent sessions',
        group: 'Panels',
        icon: 'history',
        available: hasSidePanel,
        run: () => this.panels.showSidePanel('sessions'),
      },
    );
  }
}
