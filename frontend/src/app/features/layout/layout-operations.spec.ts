import { describe, expect, it } from 'vitest';
import { LayoutNodeKind, SplitDirection, TerminalRole } from '@backend/domain';
import { paneNode, panesOf, removePane, resizeSplit, splitPane } from './layout-operations';

const agent = paneNode('agent', TerminalRole.TerminalRoleAgent);
const shell = paneNode('shell', TerminalRole.TerminalRoleShell);
const other = paneNode('other', TerminalRole.TerminalRoleShell);

describe('layout operations', () => {
  it('splits a pane into a split of two panes', () => {
    const layout = splitPane(agent, 'agent', SplitDirection.SplitDirectionHorizontal, shell);

    expect(layout.kind).toBe(LayoutNodeKind.LayoutNodeKindSplit);
    expect(panesOf(layout).map((pane) => pane.paneId)).toEqual(['agent', 'shell']);
  });

  it('adds a sibling when splitting in the direction of the parent', () => {
    const once = splitPane(agent, 'agent', SplitDirection.SplitDirectionHorizontal, shell);
    const twice = splitPane(once, 'shell', SplitDirection.SplitDirectionHorizontal, other);

    expect(twice.children?.length).toBe(3);
    expect(twice.ratios).toEqual([1 / 3, 1 / 3, 1 / 3]);
  });

  it('collapses a split left with one pane', () => {
    const split = splitPane(agent, 'agent', SplitDirection.SplitDirectionVertical, shell);

    expect(removePane(split, 'shell')).toEqual(agent);
  });

  it('keeps ratios within bounds when resizing', () => {
    expect(resizeSplit([0.5, 0.5], 0, 0.6)).toEqual([0.9, 0.09999999999999998]);
  });
});
