import { LayoutNodeKind, SplitDirection, TerminalRole, type LayoutNode } from '@backend/domain';

const MINIMUM_RATIO = 0.1;

/** Creates a pane node. */
export function paneNode(paneId: string, role: TerminalRole): LayoutNode {
  return { kind: LayoutNodeKind.LayoutNodeKindPane, paneId, role };
}

/** Lists the panes of a layout, in reading order. */
export function panesOf(node: LayoutNode): LayoutNode[] {
  if (node.kind === LayoutNodeKind.LayoutNodeKindPane) {
    return [node];
  }
  return (node.children ?? []).flatMap(panesOf);
}

/**
 * Splits a pane in two, placing the new pane after it. Splitting in the
 * direction of the parent adds a sibling instead of nesting.
 */
export function splitPane(
  node: LayoutNode,
  paneId: string,
  direction: SplitDirection,
  newPane: LayoutNode,
): LayoutNode {
  if (node.kind === LayoutNodeKind.LayoutNodeKindPane) {
    if (node.paneId !== paneId) {
      return node;
    }
    return {
      kind: LayoutNodeKind.LayoutNodeKindSplit,
      direction,
      ratios: [0.5, 0.5],
      children: [node, newPane],
    };
  }

  const children = node.children ?? [];
  const index = children.findIndex(
    (child) => child.kind === LayoutNodeKind.LayoutNodeKindPane && child.paneId === paneId,
  );
  if (index >= 0 && node.direction === direction) {
    const nextChildren = [...children.slice(0, index + 1), newPane, ...children.slice(index + 1)];
    return { ...node, children: nextChildren, ratios: evenRatios(nextChildren.length) };
  }
  return {
    ...node,
    children: children.map((child) => splitPane(child, paneId, direction, newPane)),
  };
}

/** Removes a pane; a split left with one child is replaced by that child. */
export function removePane(node: LayoutNode, paneId: string): LayoutNode | undefined {
  if (node.kind === LayoutNodeKind.LayoutNodeKindPane) {
    return node.paneId === paneId ? undefined : node;
  }
  const children = node.children ?? [];
  const ratios = node.ratios ?? evenRatios(children.length);
  const kept: LayoutNode[] = [];
  const keptRatios: number[] = [];
  children.forEach((child, index) => {
    const remaining = removePane(child, paneId);
    if (remaining) {
      kept.push(remaining);
      keptRatios.push(ratios[index]);
    }
  });
  if (kept.length === 0) {
    return undefined;
  }
  if (kept.length === 1) {
    return kept[0];
  }
  return { ...node, children: kept, ratios: normalize(keptRatios) };
}

/** Moves the boundary after child `index` of a split by `delta` of its size. */
export function resizeSplit(ratios: number[], index: number, delta: number): number[] {
  const next = [...ratios];
  const total = next[index] + next[index + 1];
  const first = Math.min(Math.max(next[index] + delta, MINIMUM_RATIO), total - MINIMUM_RATIO);
  next[index] = first;
  next[index + 1] = total - first;
  return next;
}

/** Replaces the node found by its path of child indexes. */
export function replaceAtPath(
  node: LayoutNode,
  path: number[],
  replacement: LayoutNode,
): LayoutNode {
  if (path.length === 0) {
    return replacement;
  }
  const [head, ...rest] = path;
  const children = [...(node.children ?? [])];
  children[head] = replaceAtPath(children[head], rest, replacement);
  return { ...node, children };
}

function evenRatios(count: number): number[] {
  return Array.from({ length: count }, () => 1 / count);
}

function normalize(ratios: number[]): number[] {
  const total = ratios.reduce((sum, ratio) => sum + ratio, 0);
  return ratios.map((ratio) => ratio / total);
}
