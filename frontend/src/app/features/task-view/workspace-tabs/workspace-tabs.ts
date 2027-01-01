import { Component, computed, inject, input } from '@angular/core';
import {
  LayoutNodeKind,
  TerminalRole,
  type LayoutNode,
  type LayoutTab,
  type Task,
} from '@backend/domain';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { onWindows } from '@core/runtime/desktop-host';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { LayoutDragStore } from '@features/layout/layout-drag-store';
import { TabBarDrag } from '../tab-bar-drag';
import { LayoutsStore } from '@features/layout/layouts-store';
import { FileEditorStore } from '@features/file-editor/file-editor-store';
import { activeTab } from '@features/layout/tab-operations';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { ShellsStore } from '@features/terminal/shells-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectRunStore, RUN_TAB_TITLE } from '@features/project-run/project-run-store';
import { MiddleClick } from '@shared/middle-click';
import { StatusDot } from '@shared/status-dot/status-dot';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The tabs of a workspace, with a button for a new terminal or agent. Its
 * content goes at the far end of the bar.
 */
@Component({
  selector: 'app-workspace-tabs',
  // Without tabs the bar has nothing to show: the empty state takes its place.
  host: {
    '[class.empty]': 'tabs().length === 0',
    // Dropping a pane on the free space of the bar gives it a tab of its own.
    '[class.new-tab-target]': "drag.indicator()?.kind === 'newTab'",
    '(dragover)': 'drag.hoverBar($event)',
    '(dragleave)': 'drag.indicator.set(undefined)',
    '(drop)': 'drag.dropOnBar($event)',
  },
  imports: [TranslatePipe, AgentIcon, Icon, IconButton, MiddleClick, StatusDot],
  templateUrl: './workspace-tabs.html',
  styleUrl: './workspace-tabs.css',
})
export class WorkspaceTabs {
  readonly task = input.required<Task>();
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly agentStatuses = inject(AgentStatusesStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly agents = inject(AgentsStore);
  private readonly shells = inject(ShellsStore);
  private readonly fileEditor = inject(FileEditorStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);
  protected readonly projectRuns = inject(ProjectRunStore);

  constructor() {
    void this.shells.load();
  }

  protected readonly tabs = computed(() => this.layouts.layouts()[this.task().id]?.tabs ?? []);
  protected readonly activeTabId = computed(() => {
    const layout = this.layouts.layouts()[this.task().id];
    return layout ? activeTab(layout)?.id : undefined;
  });

  /** The agent pane of a tab, or a shell where the user started an agent. */
  protected agentOf(tab: LayoutTab): LayoutNode | undefined {
    return (
      firstPane(tab.root, (pane) => pane.role === TerminalRole.TerminalRoleAgent) ??
      firstPane(
        tab.root,
        (pane) => this.terminalStates.stateOf(pane.paneId ?? '').detectedProvider !== '',
      )
    );
  }

  /** The provider of an agent pane, or of the agent detected in a shell. */
  protected providerOf(pane: LayoutNode): string {
    if (pane.role === TerminalRole.TerminalRoleAgent) {
      return pane.providerIdentifier || this.task().providerIdentifier;
    }
    return this.terminalStates.stateOf(pane.paneId ?? '').detectedProvider;
  }

  /**
   * Whether the tab runs the project: it holds the terminal of the run, or,
   * after a restart, it is the Run tab of a script terminal.
   */
  protected isRun(tab: LayoutTab): boolean {
    const runTerminal = this.projectRuns.terminalOf(this.task().id);
    if (runTerminal && firstPane(tab.root, (pane) => pane.paneId === runTerminal)) {
      return true;
    }
    return (
      tab.title === RUN_TAB_TITLE &&
      firstPane(tab.root, (pane) => pane.role === TerminalRole.TerminalRoleScript) !== undefined
    );
  }

  /** A shell running an agent takes the name of the agent. */
  protected titleOf(tab: LayoutTab): string {
    const hasAgentPane =
      firstPane(tab.root, (pane) => pane.role === TerminalRole.TerminalRoleAgent) !== undefined;
    const agent = this.agentOf(tab);
    const detected = agent ? this.terminalStates.stateOf(agent.paneId ?? '').detectedProvider : '';
    return !hasAgentPane && detected ? this.agents.displayName(detected) : tab.title;
  }

  protected isUnsaved(tab: LayoutTab): boolean {
    return !!tab.filePath && this.fileEditor.isDirty(this.task().id, tab.filePath);
  }

  protected statusOf(terminalId: string) {
    return this.agentStatuses.statusOf(terminalId);
  }

  protected readonly drag = new TabBarDrag(
    () => this.task().id,
    this.layouts,
    inject(LayoutDragStore),
  );

  protected select(tab: LayoutTab): void {
    this.layouts.selectTab(this.task().id, tab.id);
  }

  protected async close(tab: LayoutTab, event: MouseEvent): Promise<void> {
    event.stopPropagation();
    if (tab.filePath && !(await this.mayDiscard(tab.filePath))) {
      return;
    }
    const panes = this.layouts.closeTab(this.task().id, tab.id);
    await Promise.all(panes.map((pane) => this.terminalStates.close(pane.paneId ?? '')));
  }

  /** Asks before dropping unsaved edits, then forgets the file so reopening reads the disk. */
  private async mayDiscard(filePath: string): Promise<boolean> {
    const taskId = this.task().id;
    const confirmed =
      !this.fileEditor.isDirty(taskId, filePath) ||
      (await this.confirmations.ask({
        title: this.i18n.t('Close without saving?'),
        message: this.i18n.t('Your changes to this file will be lost'),
        confirmLabel: 'Close',
        tone: 'danger',
      }));
    if (confirmed) {
      this.fileEditor.forget(taskId, filePath);
    }
    return confirmed;
  }

  protected openNewMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, [
      {
        label: 'New terminal',
        icon: 'terminal',
        hint: '⌘T',
        run: () => void this.actions.newTerminal(this.task()),
      },
      ...this.administratorItems(),
      ...this.shellItems(),
      {
        label: 'New agent',
        icon: 'agent',
        hint: '⌘N',
        run: () => this.actions.newAgent(this.task()),
      },
    ]);
  }

  /** Windows alone has terminals of an administrator. */
  private administratorItems(): MenuItem[] {
    const worktreePath = this.task().worktreePath;
    if (!onWindows() || !worktreePath) {
      return [];
    }
    return [
      {
        label: 'Terminal as administrator',
        icon: 'terminal',
        run: () => void this.shells.openAsAdministrator(worktreePath),
      },
    ];
  }

  /** A choice of shell, worth showing when more than one is installed. */
  private shellItems(): MenuItem[] {
    const shells = this.shells.shells();
    if (shells.length < 2) {
      return [];
    }
    return [
      {},
      ...shells.map((shell) => ({
        label: shell.displayName,
        icon: 'terminal' as const,
        run: () => void this.actions.newTerminal(this.task(), shell),
      })),
      {},
    ];
  }
}

function firstPane(
  node: LayoutNode,
  matches: (pane: LayoutNode) => boolean,
): LayoutNode | undefined {
  if (node.kind === LayoutNodeKind.LayoutNodeKindPane) {
    return matches(node) ? node : undefined;
  }
  for (const child of node.children ?? []) {
    const found = firstPane(child, matches);
    if (found) {
      return found;
    }
  }
  return undefined;
}
