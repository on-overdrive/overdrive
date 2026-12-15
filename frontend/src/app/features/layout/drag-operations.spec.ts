import { describe, expect, it } from 'vitest';
import {
  LayoutNodeKind,
  SplitDirection,
  TerminalRole,
  type LayoutTab,
  type TerminalLayout,
} from '@backend/domain';
import { paneNode, panesOf, splitPane } from './layout-operations';
import { edgeAt, mergeTab, movePane, movePaneToTab, moveTab } from './drag-operations';

const pane = (id: string) => paneNode(id, TerminalRole.TerminalRoleShell);
const ids = (node: Parameters<typeof panesOf>[0]) => panesOf(node).map((each) => each.paneId);
const tab = (id: string, root = pane(id)): LayoutTab => ({ id, title: id, root });

describe('drag operations', () => {
  it('finds the edge under the pointer, or the centre', () => {
    expect(edgeAt(10, 50, 100, 100)).toBe('left');
    expect(edgeAt(95, 50, 100, 100)).toBe('right');
    expect(edgeAt(50, 90, 100, 100)).toBe('bottom');
    expect(edgeAt(50, 50, 100, 100)).toBe('center');
  });

  it('moves a pane beside another one, nesting a split across directions', () => {
    const row = splitPane(pane('a'), 'a', SplitDirection.SplitDirectionHorizontal, pane('b'));
    const moved = movePane(
      splitPane(row, 'b', SplitDirection.SplitDirectionHorizontal, pane('c')),
      'c',
      'a',
      'left',
    );
    expect(ids(moved)).toEqual(['c', 'a', 'b']);

    const stacked = movePane(moved, 'b', 'c', 'bottom');
    expect(ids(stacked)).toEqual(['c', 'b', 'a']);
    expect(stacked.children?.[0].direction).toBe(SplitDirection.SplitDirectionVertical);
  });

  it('swaps two panes dropped on each other', () => {
    const row = splitPane(pane('a'), 'a', SplitDirection.SplitDirectionHorizontal, pane('b'));
    expect(ids(movePane(row, 'a', 'b', 'center'))).toEqual(['b', 'a']);
  });

  it('reorders tabs', () => {
    const layout: TerminalLayout = {
      taskId: 'task',
      tabs: [tab('one'), tab('two'), tab('three')],
      activeTabId: 'one',
    };
    expect(moveTab(layout, 'one', 'three', true).tabs?.map((each) => each.id)).toEqual([
      'two',
      'three',
      'one',
    ]);
  });

  it('moves a pane to another tab or to a new one', () => {
    const layout: TerminalLayout = {
      taskId: 'task',
      tabs: [
        tab('one', splitPane(pane('a'), 'a', SplitDirection.SplitDirectionHorizontal, pane('b'))),
        tab('two'),
      ],
      activeTabId: 'one',
    };
    const moved = movePaneToTab(layout, 'b', 'two', 'new');
    expect(ids(moved.tabs![0].root)).toEqual(['a']);
    expect(ids(moved.tabs![1].root)).toEqual(['two', 'b']);
    expect(moved.activeTabId).toBe('two');

    const alone = movePaneToTab(layout, 'b', undefined, 'new');
    expect(alone.tabs?.map((each) => each.id)).toEqual(['one', 'new', 'two']);
    expect(ids(alone.tabs![1].root)).toEqual(['b']);
  });

  it('merges a tab beside a pane of another tab', () => {
    const layout: TerminalLayout = {
      taskId: 'task',
      tabs: [tab('one', pane('a')), tab('two', pane('b'))],
      activeTabId: 'one',
    };
    const merged = mergeTab(layout, 'two', 'a', 'right');
    expect(merged.tabs?.map((each) => each.id)).toEqual(['one']);
    expect(ids(merged.tabs![0].root)).toEqual(['a', 'b']);
  });

  it('leaves a file tab alone when merged into, or receiving, a pane', () => {
    const fileTab: LayoutTab = {
      id: 'file',
      title: 'a.ts',
      filePath: 'a.ts',
      root: { kind: LayoutNodeKind.$zero },
    };
    const layout: TerminalLayout = {
      taskId: 'task',
      tabs: [tab('one', pane('a')), fileTab],
      activeTabId: 'one',
    };

    expect(mergeTab(layout, 'file', 'a', 'right')).toBe(layout);
    expect(movePaneToTab(layout, 'a', 'file', 'new')).toBe(layout);
  });
});
