import { Injectable, signal } from '@angular/core';
import {
  LayoutNodeKind,
  SplitDirection,
  TerminalRole,
  WorktreeCreationStep,
  type LayoutNode,
  type TerminalLayout,
  type WorktreeCreationProgressEvent,
} from '@backend/domain';
import { Service as LayoutsService } from '@backend/features/layouts';
import type { Shell } from '@backend/features/terminals';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { mergeTab, movePane, movePaneToTab, moveTab, type DropEdge } from './drag-operations';
import { paneNode, panesOf, replaceAtPath, resizeSplit, splitPane } from './layout-operations';
import {
  activePanes,
  activeTab,
  addTab,
  addTabBehind,
  allPanes,
  closeTab,
  fileTab,
  removePaneFromLayout,
  replaceActiveRoot,
} from './tab-operations';

const SAVE_DELAY_MILLISECONDS = 400;

/** The terminal identifier of the first agent of a task, as the backend names it. */
export function firstAgentId(taskId: string): string {
  return `${taskId}:agent`;
}

/** The tabs and panes of each task, and the pane holding the focus. */
@Injectable({ providedIn: 'root' })
export class LayoutsStore {
  readonly layouts = signal<Record<string, TerminalLayout>>({});
  readonly focusedPane = signal<Record<string, string>>({});
  /** The pane the user last asked to see; the count makes asking twice react again. */
  readonly revealed = signal<{ paneId: string; count: number } | undefined>(undefined);
  /** The line of a file the user last asked to see; the count makes asking twice react again. */
  readonly revealedLine = signal<
    { taskId: string; filePath: string; line: number; count: number } | undefined
  >(undefined);
  /** The panes covering the others of their tab, at most one for each tab. */
  private readonly fullScreenPanes = signal<ReadonlySet<string>>(new Set());
  /** The layouts being read: a second read would undo a tab opened meanwhile. */
  private readonly loading = new Map<string, Promise<void>>();
  private readonly saveTimers = new Map<string, ReturnType<typeof setTimeout>>();

  constructor() {
    // The backend saves the layout showing the setup script in its own tab.
    onRuntimeEvent<WorktreeCreationProgressEvent>('worktree:creation-progress', (event) => {
      if (event.step === WorktreeCreationStep.WorktreeCreationStepRunningSetup) {
        void this.reload(event.taskId);
      }
    });
  }

  async load(taskId: string): Promise<void> {
    if (!inDesktopHost() || this.layouts()[taskId]) {
      return;
    }
    let loading = this.loading.get(taskId);
    if (!loading) {
      loading = this.reload(taskId).finally(() => this.loading.delete(taskId));
      this.loading.set(taskId, loading);
    }
    await loading;
  }

  async reload(taskId: string): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    this.setLayout(taskId, await LayoutsService.Get(taskId), false);
  }

  /** The panes of the tab on screen. */
  activeRoot(taskId: string): LayoutNode | undefined {
    const layout = this.layouts()[taskId];
    return layout ? activeTab(layout)?.root : undefined;
  }

  /** The tab holding a pane, if a tab holds it. */
  tabOf(taskId: string, paneId: string): string | undefined {
    return this.layouts()[taskId]?.tabs?.find((tab) =>
      panesOf(tab.root).some((pane) => pane.paneId === paneId),
    )?.id;
  }

  /**
   * Shows a pane: selects its tab, gives it the focus and highlights it, so
   * the user sees where it is even when it was on screen already.
   */
  reveal(taskId: string, paneId: string): boolean {
    const tabId = this.tabOf(taskId, paneId);
    if (!tabId) {
      return false;
    }
    this.selectTab(taskId, tabId);
    this.focus(taskId, paneId);
    this.revealed.update((revealed) => ({ paneId, count: (revealed?.count ?? 0) + 1 }));
    return true;
  }

  selectTab(taskId: string, tabId: string): void {
    const layout = this.layouts()[taskId];
    if (layout) {
      const next = { ...layout, activeTabId: tabId };
      this.setLayout(taskId, next);
      const firstPaneId = activePanes(next)[0]?.paneId;
      if (firstPaneId) {
        this.focus(taskId, this.fullScreenPane(taskId) || firstPaneId);
      }
    }
  }

  /** Moves to the next or previous tab. */
  selectSiblingTab(taskId: string, offset: number): void {
    const layout = this.layouts()[taskId];
    const tabs = layout?.tabs ?? [];
    if (!layout || tabs.length === 0) {
      return;
    }
    const index = tabs.findIndex((tab) => tab.id === activeTab(layout)?.id);
    this.selectTab(taskId, tabs[(index + offset + tabs.length) % tabs.length].id);
  }

  /** Opens a tab holding one pane, and shows it. */
  async openTab(taskId: string, title: string, pane: LayoutNode): Promise<void> {
    await this.load(taskId);
    const layout = this.layouts()[taskId] ?? { taskId, tabs: [], activeTabId: '' };
    this.setLayout(taskId, addTab(layout, { id: crypto.randomUUID(), title, root: pane }));
    this.focus(taskId, pane.paneId ?? '');
  }

  /**
   * Opens a tab holding one pane unless a tab holds it already, leaving the
   * tab on screen and the focus where they are.
   */
  async openTabBehind(taskId: string, title: string, pane: LayoutNode): Promise<void> {
    await this.load(taskId);
    const layout = this.layouts()[taskId];
    if (layout && !this.tabOf(taskId, pane.paneId ?? '')) {
      this.setLayout(taskId, addTabBehind(layout, { id: crypto.randomUUID(), title, root: pane }));
    }
  }

  /** Shows a file in its tab, opening the tab when none shows it, at a line. */
  async openFileTab(taskId: string, filePath: string, line: number): Promise<void> {
    await this.load(taskId);
    const layout = this.layouts()[taskId] ?? { taskId, tabs: [], activeTabId: '' };
    const existing = fileTab(layout, filePath);
    if (existing) {
      this.selectTab(taskId, existing.id);
    } else {
      const title = filePath.split('/').pop() ?? filePath;
      const root = { kind: LayoutNodeKind.$zero };
      this.setLayout(taskId, addTab(layout, { id: crypto.randomUUID(), title, filePath, root }));
    }
    this.revealedLine.update((revealed) => ({
      taskId,
      filePath,
      line,
      count: (revealed?.count ?? 0) + 1,
    }));
  }

  /** Opens a tab with a new shell, the default one when none is given. */
  openTerminalTab(taskId: string, shell?: Shell): Promise<void> {
    return this.openTab(taskId, shell?.displayName ?? 'Terminal', {
      ...paneNode(crypto.randomUUID(), TerminalRole.TerminalRoleShell),
      shellIdentifier: shell?.identifier,
    });
  }

  /**
   * Opens a tab for a new agent and returns its terminal identifier: the
   * first agent of the task when none has a pane, otherwise a new one.
   */
  async openAgentTab(taskId: string, title: string, providerIdentifier: string): Promise<string> {
    await this.load(taskId);
    const layout = this.layouts()[taskId];
    const firstAgentTaken = layout
      ? allPanes(layout).some((pane) => pane.paneId === firstAgentId(taskId))
      : false;
    const terminalId = firstAgentTaken
      ? `${firstAgentId(taskId)}:${crypto.randomUUID()}`
      : firstAgentId(taskId);
    await this.openTab(taskId, title, {
      ...paneNode(terminalId, TerminalRole.TerminalRoleAgent),
      providerIdentifier,
    });
    return terminalId;
  }

  /** Removes a tab; its terminals are closed by the caller. */
  closeTab(taskId: string, tabId: string): LayoutNode[] {
    const layout = this.layouts()[taskId];
    const tab = layout?.tabs?.find((candidate) => candidate.id === tabId);
    if (!layout || !tab) {
      return [];
    }
    this.setLayout(taskId, closeTab(layout, tabId));
    return panesOf(tab.root);
  }

  split(taskId: string, paneId: string, direction: SplitDirection): string {
    const root = this.activeRoot(taskId);
    if (!root) {
      return '';
    }
    const newPaneId = crypto.randomUUID();
    const split = panesOf(root).find((pane) => pane.paneId === paneId);
    const newPane = {
      ...paneNode(newPaneId, TerminalRole.TerminalRoleShell),
      shellIdentifier: split?.shellIdentifier,
    };
    this.updateActiveRoot(taskId, splitPane(root, paneId, direction, newPane));
    this.focus(taskId, newPaneId);
    return newPaneId;
  }

  /** Removes a pane, and its tab when it was the last pane. */
  close(taskId: string, paneId: string): void {
    const layout = this.layouts()[taskId];
    if (!layout) {
      return;
    }
    const next = removePaneFromLayout(layout, paneId);
    this.setLayout(taskId, next);
    this.focus(taskId, activePanes(next)[0]?.paneId ?? '');
  }

  resize(taskId: string, path: number[], boundaryIndex: number, delta: number): void {
    const root = this.activeRoot(taskId);
    if (!root) {
      return;
    }
    const split = path.reduce<LayoutNode>((node, index) => (node.children ?? [])[index], root);
    const ratios = resizeSplit(split.ratios ?? [], boundaryIndex, delta);
    this.updateActiveRoot(taskId, replaceAtPath(root, path, { ...split, ratios }));
  }

  /** Moves a pane beside another of its tab, or swaps them on its centre. */
  movePane(taskId: string, paneId: string, targetPaneId: string, edge: DropEdge): void {
    const root = this.activeRoot(taskId);
    if (root) {
      this.leaveFullScreen(taskId);
      this.updateActiveRoot(taskId, movePane(root, paneId, targetPaneId, edge));
      this.focus(taskId, paneId);
    }
  }

  /** Moves the panes of a tab beside a pane of the tab on screen. */
  mergeTab(
    taskId: string,
    tabId: string,
    targetPaneId: string,
    edge: Exclude<DropEdge, 'center'>,
  ): void {
    const layout = this.layouts()[taskId];
    if (layout) {
      this.leaveFullScreen(taskId);
      this.setLayout(taskId, mergeTab(layout, tabId, targetPaneId, edge));
    }
  }

  moveTab(taskId: string, tabId: string, targetTabId: string, after: boolean): void {
    const layout = this.layouts()[taskId];
    if (layout) {
      this.setLayout(taskId, moveTab(layout, tabId, targetTabId, after));
    }
  }

  /** Moves a pane to another tab, or to a new tab without one. */
  movePaneToTab(taskId: string, paneId: string, targetTabId?: string): void {
    const layout = this.layouts()[taskId];
    if (layout) {
      this.leaveFullScreen(taskId);
      this.setLayout(taskId, movePaneToTab(layout, paneId, targetTabId, crypto.randomUUID()));
      this.focus(taskId, paneId);
    }
  }

  /** The pane covering the others of the tab on screen; empty for none. */
  fullScreenPane(taskId: string): string {
    const root = this.activeRoot(taskId);
    const panes = root ? panesOf(root) : [];
    const covering = panes.find((pane) => this.fullScreenPanes().has(pane.paneId ?? ''));
    return panes.length > 1 ? (covering?.paneId ?? '') : '';
  }

  /** Makes a pane cover the others of its tab, or shows them all again. */
  toggleFullScreen(taskId: string, paneId: string): void {
    const covering = this.fullScreenPane(taskId) === paneId;
    this.leaveFullScreen(taskId);
    if (!covering) {
      this.focus(taskId, paneId);
      this.fullScreenPanes.update((panes) => new Set(panes).add(paneId));
    }
  }

  private leaveFullScreen(taskId: string): void {
    const root = this.activeRoot(taskId);
    const shown = new Set(root ? panesOf(root).map((pane) => pane.paneId) : []);
    this.fullScreenPanes.update((panes) => new Set([...panes].filter((pane) => !shown.has(pane))));
  }

  /** Gives a pane the focus; one that another covers shows again. */
  focus(taskId: string, paneId: string): void {
    const covering = this.fullScreenPane(taskId);
    if (covering && covering !== paneId) {
      this.leaveFullScreen(taskId);
    }
    this.focusedPane.update((focused) => ({ ...focused, [taskId]: paneId }));
  }

  /** Moves the focus to the next or previous pane of the tab. */
  focusSibling(taskId: string, offset: number): void {
    const root = this.activeRoot(taskId);
    if (!root) {
      return;
    }
    const panes = panesOf(root);
    const index = panes.findIndex((pane) => pane.paneId === this.focusedPane()[taskId]);
    this.focus(taskId, panes[(index + offset + panes.length) % panes.length].paneId ?? '');
  }

  private updateActiveRoot(taskId: string, root: LayoutNode): void {
    const layout = this.layouts()[taskId];
    if (layout) {
      this.setLayout(taskId, replaceActiveRoot(layout, root));
    }
  }

  private setLayout(taskId: string, layout: TerminalLayout, save = true): void {
    this.layouts.update((layouts) => ({ ...layouts, [taskId]: layout }));
    const panes = activePanes(layout);
    if (!panes.some((pane) => pane.paneId === this.focusedPane()[taskId])) {
      this.focus(taskId, panes[0]?.paneId ?? '');
    }
    if (save) {
      this.scheduleSave(taskId, layout);
    }
  }

  private scheduleSave(taskId: string, layout: TerminalLayout): void {
    clearTimeout(this.saveTimers.get(taskId));
    this.saveTimers.set(
      taskId,
      setTimeout(
        () =>
          void LayoutsService.Save({
            taskId,
            tabs: layout.tabs ?? [],
            activeTabId: layout.activeTabId,
          }),
        SAVE_DELAY_MILLISECONDS,
      ),
    );
  }
}
