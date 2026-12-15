import type { LayoutNode, LayoutTab, TerminalLayout } from '@backend/domain';
import { panesOf, removePane } from './layout-operations';

/** The tab on screen, or the first one. */
export function activeTab(layout: TerminalLayout): LayoutTab | undefined {
  const tabs = layout.tabs ?? [];
  return tabs.find((tab) => tab.id === layout.activeTabId) ?? tabs[0];
}

/** The tab showing a file, if one does. */
export function fileTab(layout: TerminalLayout, filePath: string): LayoutTab | undefined {
  return (layout.tabs ?? []).find((tab) => tab.filePath === filePath);
}

/** Adds a tab after the active one and shows it. */
export function addTab(layout: TerminalLayout, tab: LayoutTab): TerminalLayout {
  const tabs = layout.tabs ?? [];
  const activeIndex = tabs.findIndex((existing) => existing.id === layout.activeTabId);
  const position = activeIndex >= 0 ? activeIndex + 1 : tabs.length;
  return {
    ...layout,
    tabs: [...tabs.slice(0, position), tab, ...tabs.slice(position)],
    activeTabId: tab.id,
  };
}

/** Adds a tab at the end, keeping the one on screen. */
export function addTabBehind(layout: TerminalLayout, tab: LayoutTab): TerminalLayout {
  return {
    ...layout,
    tabs: [...(layout.tabs ?? []), tab],
    activeTabId: activeTab(layout)?.id ?? tab.id,
  };
}

/** Removes a tab; the tab before it, or the next one, is shown. */
export function closeTab(layout: TerminalLayout, tabId: string): TerminalLayout {
  const tabs = layout.tabs ?? [];
  const index = tabs.findIndex((tab) => tab.id === tabId);
  if (index < 0) {
    return layout;
  }
  const remaining = tabs.filter((tab) => tab.id !== tabId);
  const activeTabId =
    layout.activeTabId === tabId
      ? (remaining[Math.max(0, index - 1)]?.id ?? '')
      : layout.activeTabId;
  return { ...layout, tabs: remaining, activeTabId };
}

/** Replaces the panes of the active tab. */
export function replaceActiveRoot(layout: TerminalLayout, root: LayoutNode): TerminalLayout {
  const active = activeTab(layout);
  if (!active) {
    return layout;
  }
  return {
    ...layout,
    tabs: (layout.tabs ?? []).map((tab) => (tab.id === active.id ? { ...tab, root } : tab)),
  };
}

/** Removes a pane from its tab, and the tab when it was its last pane. */
export function removePaneFromLayout(layout: TerminalLayout, paneId: string): TerminalLayout {
  const tab = (layout.tabs ?? []).find((candidate) =>
    panesOf(candidate.root).some((pane) => pane.paneId === paneId),
  );
  if (!tab) {
    return layout;
  }
  const remaining = removePane(tab.root, paneId);
  if (!remaining) {
    return closeTab(layout, tab.id);
  }
  return {
    ...layout,
    tabs: (layout.tabs ?? []).map((candidate) =>
      candidate.id === tab.id ? { ...candidate, root: remaining } : candidate,
    ),
  };
}

/** Every pane of every tab. */
export function allPanes(layout: TerminalLayout): LayoutNode[] {
  return (layout.tabs ?? []).flatMap((tab) => panesOf(tab.root));
}

/** The panes of the tab on screen. */
export function activePanes(layout: TerminalLayout): LayoutNode[] {
  const tab = activeTab(layout);
  return tab ? panesOf(tab.root) : [];
}
