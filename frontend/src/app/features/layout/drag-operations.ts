import {
  LayoutNodeKind,
  SplitDirection,
  TerminalRole,
  type LayoutNode,
  type LayoutTab,
  type TerminalLayout,
} from '@backend/domain';
import { panesOf, removePane } from './layout-operations';
import { closeTab, removePaneFromLayout } from './tab-operations';

/** Where something is dropped on a pane: beside one of its edges, or on it. */
export type DropEdge = 'left' | 'right' | 'top' | 'bottom' | 'center';

/** Share of a pane, from each edge, that drops beside it rather than on it. */
export const EDGE_SHARE = 0.25;

/** The edge of a pane a pointer is over, from its position in the pane. */
export function edgeAt(x: number, y: number, width: number, height: number): DropEdge {
  const distances: [DropEdge, number][] = [
    ['left', x / width],
    ['right', 1 - x / width],
    ['top', y / height],
    ['bottom', 1 - y / height],
  ];
  const [edge, distance] = distances.reduce((closest, candidate) =>
    candidate[1] < closest[1] ? candidate : closest,
  );
  return distance < EDGE_SHARE ? edge : 'center';
}

/**
 * Places a node beside a pane, before or after it along the direction of the
 * edge. In a split of that direction it becomes a sibling; otherwise the
 * pane and the node share a new split.
 */
export function placeBeside(
  node: LayoutNode,
  targetPaneId: string,
  edge: Exclude<DropEdge, 'center'>,
  placed: LayoutNode,
): LayoutNode {
  const direction =
    edge === 'left' || edge === 'right'
      ? SplitDirection.SplitDirectionHorizontal
      : SplitDirection.SplitDirectionVertical;
  const before = edge === 'left' || edge === 'top';
  if (node.kind === LayoutNodeKind.LayoutNodeKindPane) {
    if (node.paneId !== targetPaneId) {
      return node;
    }
    return {
      kind: LayoutNodeKind.LayoutNodeKindSplit,
      direction,
      ratios: [0.5, 0.5],
      children: before ? [placed, node] : [node, placed],
    };
  }
  const children = node.children ?? [];
  const index = children.findIndex(
    (child) => child.kind === LayoutNodeKind.LayoutNodeKindPane && child.paneId === targetPaneId,
  );
  if (index >= 0 && node.direction === direction) {
    const position = before ? index : index + 1;
    const next = [...children.slice(0, position), placed, ...children.slice(position)];
    return { ...node, children: next, ratios: next.map(() => 1 / next.length) };
  }
  return {
    ...node,
    children: children.map((child) => placeBeside(child, targetPaneId, edge, placed)),
  };
}

/** Exchanges the places of two panes. */
export function swapPanes(node: LayoutNode, first: string, second: string): LayoutNode {
  const panes = panesOf(node);
  const firstPane = panes.find((pane) => pane.paneId === first);
  const secondPane = panes.find((pane) => pane.paneId === second);
  if (!firstPane || !secondPane) {
    return node;
  }
  const swap = (current: LayoutNode): LayoutNode => {
    if (current.kind === LayoutNodeKind.LayoutNodeKindPane) {
      if (current.paneId === first) return secondPane;
      if (current.paneId === second) return firstPane;
      return current;
    }
    return { ...current, children: (current.children ?? []).map(swap) };
  };
  return swap(node);
}

/** Moves a pane beside another one of the same tab, or swaps them on its centre. */
export function movePane(
  root: LayoutNode,
  paneId: string,
  targetPaneId: string,
  edge: DropEdge,
): LayoutNode {
  if (paneId === targetPaneId) {
    return root;
  }
  if (edge === 'center') {
    return swapPanes(root, paneId, targetPaneId);
  }
  const pane = panesOf(root).find((candidate) => candidate.paneId === paneId);
  const remaining = removePane(root, paneId);
  if (!pane || !remaining) {
    return root;
  }
  return placeBeside(remaining, targetPaneId, edge, pane);
}

/** Moves a tab before or after another one. */
export function moveTab(
  layout: TerminalLayout,
  tabId: string,
  targetTabId: string,
  after: boolean,
): TerminalLayout {
  const tabs = layout.tabs ?? [];
  const moved = tabs.find((tab) => tab.id === tabId);
  if (!moved || tabId === targetTabId) {
    return layout;
  }
  const others = tabs.filter((tab) => tab.id !== tabId);
  const index = others.findIndex((tab) => tab.id === targetTabId);
  if (index < 0) {
    return layout;
  }
  const position = after ? index + 1 : index;
  return { ...layout, tabs: [...others.slice(0, position), moved, ...others.slice(position)] };
}

/**
 * Moves a pane to another tab, to the right of its panes, or to a new tab
 * of its own when no tab is given. The tab receiving it is shown.
 */
export function movePaneToTab(
  layout: TerminalLayout,
  paneId: string,
  targetTabId: string | undefined,
  newTabId: string,
): TerminalLayout {
  const pane = (layout.tabs ?? [])
    .flatMap((tab) => panesOf(tab.root))
    .find((candidate) => candidate.paneId === paneId);
  const source = tabOfPane(layout, paneId);
  const target = (layout.tabs ?? []).find((tab) => tab.id === targetTabId);
  if (!pane || !source || source.id === targetTabId || target?.filePath) {
    return layout;
  }
  if (!targetTabId && panesOf(source.root).length === 1) {
    return layout;
  }
  const without = removePaneFromLayout(layout, paneId);
  const tabs = without.tabs ?? [];
  if (!targetTabId) {
    const sourceIndex = tabs.findIndex((tab) => tab.id === source.id);
    const tab: LayoutTab = { id: newTabId, title: titleOf(pane), root: pane };
    const position = sourceIndex >= 0 ? sourceIndex + 1 : tabs.length;
    return {
      ...without,
      tabs: [...tabs.slice(0, position), tab, ...tabs.slice(position)],
      activeTabId: newTabId,
    };
  }
  return {
    ...without,
    tabs: tabs.map((tab) =>
      tab.id === targetTabId ? { ...tab, root: appendRight(tab.root, pane) } : tab,
    ),
    activeTabId: targetTabId,
  };
}

/** Moves every pane of a tab beside a pane of another tab, and drops the tab. */
export function mergeTab(
  layout: TerminalLayout,
  tabId: string,
  targetPaneId: string,
  edge: Exclude<DropEdge, 'center'>,
): TerminalLayout {
  const merged = (layout.tabs ?? []).find((tab) => tab.id === tabId);
  const target = tabOfPane(layout, targetPaneId);
  if (!merged || !target || target.id === tabId || merged.filePath) {
    return layout;
  }
  const closed = closeTab(layout, tabId);
  return {
    ...closed,
    tabs: (closed.tabs ?? []).map((tab) =>
      tab.id === target.id
        ? { ...tab, root: placeBeside(tab.root, targetPaneId, edge, merged.root) }
        : tab,
    ),
    activeTabId: target.id,
  };
}

function tabOfPane(layout: TerminalLayout, paneId: string): LayoutTab | undefined {
  return (layout.tabs ?? []).find((tab) =>
    panesOf(tab.root).some((pane) => pane.paneId === paneId),
  );
}

/** Adds a pane at the right end of a tab. */
function appendRight(root: LayoutNode, pane: LayoutNode): LayoutNode {
  if (
    root.kind === LayoutNodeKind.LayoutNodeKindSplit &&
    root.direction === SplitDirection.SplitDirectionHorizontal
  ) {
    const children = [...(root.children ?? []), pane];
    return { ...root, children, ratios: children.map(() => 1 / children.length) };
  }
  return {
    kind: LayoutNodeKind.LayoutNodeKindSplit,
    direction: SplitDirection.SplitDirectionHorizontal,
    ratios: [0.5, 0.5],
    children: [root, pane],
  };
}

function titleOf(pane: LayoutNode): string {
  return pane.role === TerminalRole.TerminalRoleAgent ? 'Agent' : 'Terminal';
}
