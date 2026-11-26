import { Injectable, signal } from '@angular/core';
import {
  SplitDirection,
  TerminalRole,
  WorktreeCreationStep,
  type LayoutNode,
  type TerminalLayout,
  type WorktreeCreationProgressEvent,
} from '@backend/domain';
import { Service as LayoutsService } from '@backend/features/layouts';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import {
  paneNode,
  panesOf,
  removePane,
  replaceAtPath,
  resizeSplit,
  splitPane,
} from './layout-operations';

const SAVE_DELAY_MILLISECONDS = 400;

/** The terminal layout of each task, and the pane holding the focus. */
@Injectable({ providedIn: 'root' })
export class LayoutsStore {
  readonly layouts = signal<Record<string, LayoutNode>>({});
  readonly focusedPane = signal<Record<string, string>>({});
  private readonly saveTimers = new Map<string, ReturnType<typeof setTimeout>>();

  constructor() {
    // The backend saves a layout showing the setup script under the agent.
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
    const layout: TerminalLayout = await LayoutsService.Get(taskId);
    this.setLayout(taskId, layout.root, false);
  }

  /** Reloads a layout the backend changed, such as the setup layout. */
  async reload(taskId: string): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const layout = await LayoutsService.Get(taskId);
    this.setLayout(taskId, layout.root, false);
  }

  split(taskId: string, paneId: string, direction: SplitDirection): string {
    const root = this.layouts()[taskId];
    if (!root) {
      return '';
    }
    const newPaneId = crypto.randomUUID();
    this.setLayout(
      taskId,
      splitPane(root, paneId, direction, paneNode(newPaneId, TerminalRole.TerminalRoleShell)),
    );
    this.focus(taskId, newPaneId);
    return newPaneId;
  }

  /** Opens a new shell next to the focused pane of a workspace. */
  async addShell(taskId: string): Promise<void> {
    await this.load(taskId);
    const root = this.layouts()[taskId];
    if (root) {
      this.split(taskId, this.anchorPane(taskId, root), SplitDirection.SplitDirectionHorizontal);
    }
  }

  /** Shows the agent pane of a workspace, adding it beside the others. */
  async ensureAgentPane(taskId: string): Promise<void> {
    await this.load(taskId);
    const root = this.layouts()[taskId];
    const agentPaneId = `${taskId}:agent`;
    if (!root) {
      return;
    }
    if (!panesOf(root).some((pane) => pane.paneId === agentPaneId)) {
      const withAgent = splitPane(
        root,
        this.anchorPane(taskId, root),
        SplitDirection.SplitDirectionHorizontal,
        paneNode(agentPaneId, TerminalRole.TerminalRoleAgent),
      );
      this.setLayout(taskId, withAgent);
    }
    this.focus(taskId, agentPaneId);
  }

  private anchorPane(taskId: string, root: LayoutNode): string {
    const focused = this.focusedPane()[taskId];
    const panes = panesOf(root);
    return panes.some((pane) => pane.paneId === focused)
      ? focused
      : (panes[panes.length - 1]?.paneId ?? '');
  }

  close(taskId: string, paneId: string): void {
    const root = this.layouts()[taskId];
    const remaining = root ? removePane(root, paneId) : undefined;
    if (!remaining) {
      return;
    }
    this.setLayout(taskId, remaining);
    this.focus(taskId, panesOf(remaining)[0]?.paneId ?? '');
  }

  resize(taskId: string, path: number[], boundaryIndex: number, delta: number): void {
    const root = this.layouts()[taskId];
    if (!root) {
      return;
    }
    const split = path.reduce<LayoutNode>((node, index) => (node.children ?? [])[index], root);
    const ratios = resizeSplit(split.ratios ?? [], boundaryIndex, delta);
    this.setLayout(taskId, replaceAtPath(root, path, { ...split, ratios }));
  }

  focus(taskId: string, paneId: string): void {
    this.focusedPane.update((focused) => ({ ...focused, [taskId]: paneId }));
  }

  /** Moves the focus to the next or previous pane. */
  focusSibling(taskId: string, offset: number): void {
    const root = this.layouts()[taskId];
    if (!root) {
      return;
    }
    const panes = panesOf(root);
    const index = panes.findIndex((pane) => pane.paneId === this.focusedPane()[taskId]);
    this.focus(taskId, panes[(index + offset + panes.length) % panes.length].paneId ?? '');
  }

  private setLayout(taskId: string, root: LayoutNode, save = true): void {
    this.layouts.update((layouts) => ({ ...layouts, [taskId]: root }));
    if (!this.focusedPane()[taskId]) {
      this.focus(taskId, panesOf(root)[0]?.paneId ?? '');
    }
    if (save) {
      this.scheduleSave(taskId, root);
    }
  }

  private scheduleSave(taskId: string, root: LayoutNode): void {
    clearTimeout(this.saveTimers.get(taskId));
    this.saveTimers.set(
      taskId,
      setTimeout(() => void LayoutsService.Save({ taskId, root }), SAVE_DELAY_MILLISECONDS),
    );
  }
}
