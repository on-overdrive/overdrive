import { describe, expect, it } from 'vitest';
import { LayoutNodeKind, TerminalRole, type LayoutTab, type TerminalLayout } from '@backend/domain';
import { paneNode, splitPane } from './layout-operations';
import {
  activeTab,
  addTab,
  addTabBehind,
  closeTab,
  fileTab,
  removePaneFromLayout,
} from './tab-operations';
import { SplitDirection } from '@backend/domain';

const tab = (id: string, paneId: string): LayoutTab => ({
  id,
  title: id,
  root: paneNode(paneId, TerminalRole.TerminalRoleShell),
});
const layout = (): TerminalLayout => ({
  taskId: 'task',
  tabs: [tab('first', 'a'), tab('second', 'b')],
  activeTabId: 'first',
});

describe('tab operations', () => {
  it('adds a tab after the active one and shows it', () => {
    const next = addTab(layout(), tab('new', 'c'));

    expect(next.tabs?.map((existing) => existing.id)).toEqual(['first', 'new', 'second']);
    expect(next.activeTabId).toBe('new');
  });

  it('adds a tab behind without leaving the one on screen', () => {
    const next = addTabBehind(layout(), tab('new', 'c'));

    expect(next.tabs?.map((existing) => existing.id)).toEqual(['first', 'second', 'new']);
    expect(next.activeTabId).toBe('first');
    expect(addTabBehind({ ...layout(), tabs: [] }, tab('new', 'c')).activeTabId).toBe('new');
  });

  it('shows the previous tab when the active one closes', () => {
    const next = closeTab({ ...layout(), activeTabId: 'second' }, 'second');

    expect(activeTab(next)?.id).toBe('first');
  });

  it('closes a tab with its last pane but keeps a tab with other panes', () => {
    expect(removePaneFromLayout(layout(), 'b').tabs?.length).toBe(1);

    const split = {
      ...layout(),
      tabs: [
        {
          ...tab('first', 'a'),
          root: splitPane(
            paneNode('a', TerminalRole.TerminalRoleShell),
            'a',
            SplitDirection.SplitDirectionHorizontal,
            paneNode('z', TerminalRole.TerminalRoleShell),
          ),
        },
      ],
    };
    expect(removePaneFromLayout(split, 'z').tabs?.length).toBe(1);
  });

  it('fileTab finds the tab showing a file and ignores terminal tabs', () => {
    const fileTabOfA: LayoutTab = {
      id: 'file',
      title: 'a.ts',
      filePath: 'src/a.ts',
      root: { kind: LayoutNodeKind.$zero },
    };
    const withFile = { ...layout(), tabs: [...(layout().tabs ?? []), fileTabOfA] };

    expect(fileTab(withFile, 'src/a.ts')?.id).toBe('file');
    expect(fileTab(withFile, 'src/b.ts')).toBeUndefined();
  });
});
