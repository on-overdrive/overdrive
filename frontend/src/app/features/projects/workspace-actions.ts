import { inject, Injectable } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import type { Project, ProjectGroup, Task } from '@backend/domain';
import type { Workflow } from '@backend/features/workflows';
import type { Shell } from '@backend/features/terminals';
import { Service as SourceControlService } from '@backend/features/sourcecontrol';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { WithoutHooks } from '@core/dialogs/without-hooks';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeOrderStore } from '@core/workspace/worktree-order-store';
import { TaskStatus } from '@backend/domain';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { FactoryStore } from '@features/factory/factory-store';
import { stageIcon } from '@features/factory/stage-icon';
import { PanelsStore } from '@core/workspace/panels-store';
import { panesOf } from '@features/layout/layout-operations';
import { activeTab } from '@features/layout/tab-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { AgentStarter } from '@features/tasks/agent-starter';
import { issueKeyOf } from '@features/tasks/branch-naming';
import { AgentsStore } from '@core/workspace/agents-store';
import { ACCOUNT_PROVIDER, ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { EditorsStore } from '@core/workspace/editors-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { WorktreeHookSetupStore } from '@features/worktree-hook-setup/worktree-hook-setup-store';
import { ProjectFilterStore } from './project-filter-store';
import { SidebarReveal } from './sidebar-reveal';
import { siblingStop, tabStops } from './tab-cycle';
import { openExternalUrl } from '@core/runtime/external-link';

/** How much each agent status needs the user, to pick the agent to show. */
const ATTENTION_RANK: Partial<Record<TaskStatus, number>> = {
  [TaskStatus.TaskStatusWaitingForInput]: 3,
  [TaskStatus.TaskStatusFailed]: 2,
  [TaskStatus.TaskStatusCompleted]: 1,
};

/** What can be done with projects and workspaces, from menus and buttons. */
@Injectable({ providedIn: 'root' })
export class WorkspaceActions {
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly worktreeOrder = inject(WorktreeOrderStore);
  private readonly selection = inject(SelectionStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly agentStatuses = inject(AgentStatusesStore);
  private readonly trackers = inject(IssueTrackersStore);
  private readonly branchGroups = inject(BranchGroupsStore);
  private readonly prompts = inject(PromptStore);
  private readonly editors = inject(EditorsStore);
  private readonly i18n = inject(I18nStore);
  private readonly withoutHooks = inject(WithoutHooks);
  private readonly filters = inject(ProjectFilterStore);
  private readonly sidebar = inject(SidebarReveal);
  private readonly hookSetup = inject(WorktreeHookSetupStore);
  private readonly agents = inject(AgentsStore);
  private readonly agentStarter = inject(AgentStarter);
  private readonly claudeAccounts = inject(ClaudeAccountsStore);
  private readonly factory = inject(FactoryStore);
  private readonly panels = inject(PanelsStore);

  /** Opens a folder in each installed editor, or in the file manager. */
  private openInItems(folder: string): MenuItem[] {
    const run = (operation: () => Promise<void>) => () =>
      void operation().catch((error) => this.toasts.showFailure(error));
    return [
      ...this.editors.editors().map((editor) => ({
        label: this.i18n.t('Open in {name}', { name: editor.name }),
        icon: 'external' as const,
        run: run(() => this.editors.open(editor.identifier, folder)),
      })),
      {
        label: onMacOS() ? 'Reveal in Finder' : 'Show in the file manager',
        icon: 'folder' as const,
        run: run(() => this.editors.reveal(folder)),
      },
    ];
  }

  /** The entries of the "+" button of the project list. */
  addProjectItems(): MenuItem[] {
    return [
      { label: 'Open a folder…', icon: 'folder', run: () => void this.openFolder() },
      {
        label: 'Clone a repository…',
        icon: 'branch',
        run: () => this.selection.cloneOpen.set(true),
      },
    ];
  }

  /** The context menu of a project, or of one of its workspaces. */
  menuFor(project: Project, task?: Task): MenuItem[] {
    const workspace = task ?? this.tasks.mainOf(project.id);
    const items: MenuItem[] = [
      {
        label: 'New worktree',
        icon: 'branch',
        disabled: !project.gitRepository,
        hint: project.gitRepository ? undefined : 'needs git',
        run: () => this.newWorktree(project),
      },
      {
        label: 'Open a branch in a worktree…',
        icon: 'branch',
        disabled: !project.gitRepository,
        hint: project.gitRepository ? undefined : 'needs git',
        run: () => this.selection.projectIdForBranch.set(project.id),
      },
      {
        label: 'New terminal',
        icon: 'terminal',
        disabled: !workspace,
        run: () => workspace && void this.newTerminal(workspace),
      },
      {
        label: 'New agent',
        icon: 'agent',
        disabled: !workspace,
        run: () => workspace && this.newAgent(workspace),
      },
      {},
      ...this.openInItems(workspace?.worktreePath || project.path),
      {},
      {
        label: 'Rename the branch…',
        icon: 'edit',
        disabled: !project.gitRepository || !workspace?.branch,
        hint: project.gitRepository ? workspace?.branch : 'needs git',
        run: () => workspace && void this.renameBranch(workspace),
      },
      {},
    ];
    const group = workspace ? this.branchGroups.linkedGroupOf(workspace) : undefined;
    const siblings = (group?.members ?? []).filter((member) => member.task.id !== workspace?.id);
    if (siblings.length > 0) {
      items.push(
        ...siblings.map((member) => ({
          label: this.i18n.t('Go to {name}', { name: member.project.name }),
          icon: 'branch' as const,
          hint: 'same branch',
          run: () => this.selection.select(member.task.id),
        })),
        {},
      );
    }
    const issueKey =
      task && this.trackers.connected() ? issueKeyOf(task.title, task.branch) : undefined;
    if (issueKey) {
      items.push(
        {
          label: this.i18n.t('Open {key} in {tracker}', {
            key: issueKey,
            tracker: this.trackers.nameOf(this.trackers.trackerOf(issueKey) ?? 'jira'),
          }),
          icon: 'external',
          run: () => void openExternalUrl(this.trackers.issueUrl(issueKey)),
        },
        {},
      );
    }
    if (task && task.kind !== 'main') {
      items.push(
        ...this.orderItems(task),
        ...this.factoryItems(task),
        {},
        {
          label: 'Delete the worktree…',
          icon: 'trash',
          tone: 'danger',
          run: () => this.selection.openDeletion(task.id),
        },
      );
    } else {
      items.push(
        project.pinned
          ? {
              label: 'Unpin',
              icon: 'unpin',
              run: () => void this.projects.setPinned(project.id, false),
            }
          : {
              label: 'Pin to the top',
              icon: 'pin',
              run: () => void this.projects.setPinned(project.id, true),
            },
        ...this.groupItems(project),
        { label: 'Hide', icon: 'hide', run: () => void this.projects.setHidden(project.id, true) },
        {
          label: 'Customize the icon…',
          icon: 'edit',
          run: () => this.selection.projectIdForAvatar.set(project.id),
        },
        {},
        {
          label: 'Remove the project',
          icon: 'trash',
          tone: 'danger',
          run: () => void this.removeProject(project),
        },
      );
    }
    return items;
  }

  /** The entries that move a worktree among those of its project, for those who do not drag. */
  private orderItems(task: Task): MenuItem[] {
    const previous = this.worktreeOrder.neighbor(task, -1);
    const next = this.worktreeOrder.neighbor(task, 1);
    return [
      {
        label: 'Move up',
        icon: 'push',
        disabled: !previous,
        run: () => previous && void this.worktreeOrder.drop(task, previous, 'before'),
      },
      {
        label: 'Move down',
        icon: 'pull',
        disabled: !next,
        run: () => next && void this.worktreeOrder.drop(task, next, 'after'),
      },
    ];
  }

  /** The entry that puts a worktree in the factory, or takes it out. */
  private factoryItems(task: Task): MenuItem[] {
    const workflows = this.factory.workflows();
    if (!this.panels.factoryEnabled() || workflows.length === 0) {
      return [];
    }
    const entry = this.factory.entryOf(task.id);
    if (entry) {
      return [
        {},
        {
          label: 'Remove from the factory',
          icon: 'factory',
          run: () => void this.factory.removeTask(entry),
        },
      ];
    }
    const add = (workflow: Workflow) => () => void this.factory.addTask(task, workflow);
    return [
      {},
      workflows.length === 1
        ? { label: 'Add to the factory', icon: 'factory', run: add(workflows[0]) }
        : {
            label: 'Add to the factory',
            icon: 'factory',
            items: workflows.map((workflow) => ({
              label: workflow.name,
              icon: stageIcon(workflow.icon),
              run: add(workflow),
            })),
          },
    ];
  }

  /** The context menu of a group card. */
  groupMenuFor(group: ProjectGroup): MenuItem[] {
    return [
      group.pinned
        ? {
            label: 'Unpin',
            icon: 'unpin',
            run: () => void this.projects.setGroupPinned(group.id, false),
          }
        : {
            label: 'Pin to the top',
            icon: 'pin',
            run: () => void this.projects.setGroupPinned(group.id, true),
          },
      {
        label: 'Edit the group…',
        icon: 'edit',
        run: () => this.selection.groupDialog.set({ groupId: group.id }),
      },
      {
        label: 'Delete the group',
        icon: 'trash',
        tone: 'danger',
        run: () => void this.projects.deleteGroup(group.id),
      },
    ];
  }

  /**
   * The group entries of the project menu: a submenu that moves it to another
   * group or a new one, and leaving its group.
   */
  private groupItems(project: Project): MenuItem[] {
    const others = this.projects.groups().filter((group) => group.id !== project.groupId);
    const newGroup: MenuItem = {
      label: 'New group…',
      icon: 'folderPlus',
      run: () => this.selection.groupDialog.set({ projectId: project.id }),
    };
    const items: MenuItem[] =
      others.length === 0
        ? [newGroup]
        : [
            {
              label: 'Move to group',
              icon: 'folder',
              items: [
                ...others.map((group) => ({
                  label: group.name,
                  icon: 'folder' as const,
                  run: () => void this.projects.place(project.id, group.id, 'into'),
                })),
                {},
                newGroup,
              ],
            },
          ];
    if (project.groupId) {
      items.push({
        label: 'Remove from the group',
        icon: 'folder',
        run: () => void this.projects.place(project.id, project.groupId, 'after'),
      });
    }
    return items;
  }

  /** New task of a project: a worktree in git, an agent in a plain folder. */
  newTask(project: Project): void {
    const main = this.tasks.mainOf(project.id);
    if (project.gitRepository) {
      this.newWorktree(project);
    } else if (main) {
      this.newAgent(main);
    }
  }

  /**
   * Goes to the next or previous open tab, across the workspaces and the
   * projects, in the order of the sidebar.
   */
  async cycleTabs(offset: number): Promise<void> {
    const projects = this.filters.listed();
    const listedProjects = new Set(projects.map((project) => project.id));
    const tasks = this.tasks.tasks().filter((task) => listedProjects.has(task.projectId));
    await Promise.all(tasks.map((task) => this.layouts.load(task.id)));
    const layouts = this.layouts.layouts();
    const taskId = this.selection.taskId();
    const current = layouts[taskId];
    const next = siblingStop(
      tabStops(projects, tasks, layouts),
      { taskId, tabId: (current && activeTab(current)?.id) ?? '' },
      offset,
    );
    if (next) {
      this.selection.select(next.taskId);
      this.layouts.selectTab(next.taskId, next.tabId);
    }
  }

  /**
   * Shows a task, in the sidebar too, and, inside it, the tab of the agent that needs the user
   * most: one waiting for an answer, then a failed one, then a finished turn.
   */
  async jumpTo(task: Task): Promise<void> {
    this.selection.select(task.id);
    this.sidebar.reveal(task);
    await this.layouts.load(task.id);
    await this.agentStatuses.load(task.id);
    const layout = this.layouts.layouts()[task.id];
    let best: { tabId: string; paneId: string; rank: number } | undefined;
    for (const tab of layout?.tabs ?? []) {
      for (const pane of panesOf(tab.root)) {
        const rank = ATTENTION_RANK[this.agentStatuses.statusOf(pane.paneId ?? '')] ?? 0;
        if (rank > 0 && (!best || rank > best.rank)) {
          best = { tabId: tab.id, paneId: pane.paneId ?? '', rank };
        }
      }
    }
    if (best) {
      this.layouts.selectTab(task.id, best.tabId);
      this.layouts.focus(task.id, best.paneId);
    }
  }

  /**
   * Renames the branch checked out in a workspace. A branch that followed a
   * remote branch of its old name stops following it, so the next push
   * publishes the new name.
   */
  async renameBranch(workspace: Task): Promise<void> {
    // The remote can be renamed too when the branch follows one of its name.
    const status = await SourceControlService.Status(workspace.worktreePath).catch(() => undefined);
    const followed = status?.upstream.endsWith(`/${workspace.branch}`) ? status.upstream : '';
    const answer = await this.prompts.askWithOption({
      title: 'Rename the branch',
      label: 'New name',
      initialValue: workspace.branch,
      confirmLabel: 'Rename',
      option: followed
        ? {
            label: this.i18n.t('Also rename {branch} on the remote', { branch: followed }),
            hint: 'Publishes the new name and deletes the old one. A pull request open on the old branch gets closed.',
          }
        : undefined,
    });
    if (!answer || answer.value === workspace.branch) {
      return;
    }
    try {
      const rename = (withoutHooks: boolean) =>
        SourceControlService.RenameBranch({
          worktreePath: workspace.worktreePath,
          name: answer.value,
          renameRemote: answer.checked,
          withoutHooks,
        });
      const renamed = await this.withoutHooks.offer(
        'rename',
        () => rename(false),
        () => rename(true),
      );
      this.toasts.show(
        renamed.renamedRemote
          ? this.i18n.t('Renamed to {name}, here and on the remote', { name: renamed.name })
          : renamed.droppedUpstream
            ? this.i18n.t(
                'Renamed to {name}. The remote still has {previous}; the next push publishes {name}.',
                { name: renamed.name, previous: renamed.previousName },
              )
            : this.i18n.t('Renamed to {name}', { name: renamed.name }),
        'success',
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  newWorktree(project: Project): void {
    this.selection.openNewTask(project.id);
  }

  async newTerminal(task: Task, shell?: Shell): Promise<void> {
    this.selection.select(task.id);
    await this.layouts.openTerminalTab(task.id, shell);
  }

  /**
   * Starts an agent in the workspace; asks which one only when there is a
   * choice, of agent or of Claude account.
   */
  newAgent(task: Task): void {
    const usable = this.agents.usable();
    const choosesAccount =
      usable[0]?.identifier === ACCOUNT_PROVIDER && this.claudeAccounts.configured();
    if (usable.length !== 1 || choosesAccount) {
      this.selection.openNewAgent(task.id);
      return;
    }
    this.agentStarter
      .start(task, usable[0].identifier)
      .catch((error: unknown) => this.toasts.showFailure(error));
  }

  async openFolder(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: this.i18n.t('Open a folder'),
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: this.i18n.t('Open'),
    });
    if (!path || Array.isArray(path)) {
      return;
    }
    try {
      await this.welcome(await this.projects.add(path));
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Selects the main workspace of a new project and warns about plain folders. */
  async welcome(project: Project): Promise<void> {
    await this.tasks.refresh();
    const main = this.tasks.mainOf(project.id);
    if (main) {
      this.selection.select(main.id);
    }
    if (!project.gitRepository) {
      await this.confirmations.ask({
        title: this.i18n.t('{project} is not a git repository', { project: project.name }),
        message:
          'Worktrees will not be available: agents and terminals work directly in the folder, and changes cannot be reviewed or committed here.',
        confirmLabel: 'Understood',
        tone: 'primary',
        acknowledgeOnly: true,
      });
    } else {
      this.toasts.show(this.i18n.t('{name} added', { name: project.name }), 'success');
      await this.hookSetup.offer(project);
    }
  }

  private async removeProject(project: Project): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: `Remove ${project.name}?`,
      message:
        'Overdrive forgets the project and its workspaces. The folder and the worktrees stay on disk.',
      confirmLabel: 'Remove',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.projects.remove(project.id);
      await this.tasks.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
