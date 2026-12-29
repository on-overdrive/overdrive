import type { Stage, Workflow } from '@backend/features/workflows';
import { entryStage } from './factory-task';
import { STAGE_HEIGHT, type Point } from './graph-geometry';
import { inputOf } from './workflow-input';
import { COLUMN_STEP, ROW_STEP } from './workflow-templates';

/** The space between two rows, for the links and their conditions. */
const ROW_GAP = ROW_STEP - STAGE_HEIGHT;
/** Each pass brings the stages closer to those they are linked to; a few settle the order. */
const ORDER_PASSES = 4;

/** A stage in its row, or the room a longer link takes to go through it. */
interface Cell {
  stage?: Stage;
  above: Cell[];
  below: Cell[];
}

/** An arrow of the graph, from a row to one under it. */
type Edge = [fromId: string, toId: string];

/**
 * Arranges the stages in rows, each under those that lead to it, around the
 * stage new tasks enter by, which stays in place. The links that go back
 * count as the way there.
 */
export function arranged(workflow: Workflow, heightOf: (stage: Stage) => number): Workflow {
  const stages = workflow.stages ?? [];
  const entry = entryStage(workflow);
  if (!entry) {
    return workflow;
  }
  const rows = orderedRows(stages, edgesDown(workflow, entry.id));
  const places = new Map<string, Point>();
  let y = 0;
  for (const row of rows) {
    row.forEach(({ stage }, index) => {
      if (stage) {
        places.set(stage.id, { x: (index - (row.length - 1) / 2) * COLUMN_STEP, y });
      }
    });
    y += Math.max(...row.map(({ stage }) => (stage ? heightOf(stage) : 0))) + ROW_GAP;
  }
  const origin = places.get(entry.id)!;
  const placed = {
    ...workflow,
    stages: stages.map((stage) => {
      const place = places.get(stage.id)!;
      return {
        ...stage,
        x: Math.round(entry.x + place.x - origin.x),
        y: Math.round(entry.y + place.y - origin.y),
      };
    }),
  };
  if (!workflow.input) {
    return placed;
  }
  const { x, y: top } = inputOf({ ...placed, input: undefined });
  return { ...placed, input: { ...workflow.input, x, y: top } };
}

/** Puts the stages and the input where they are in another version of the workflow. */
export function withPlacesOf(workflow: Workflow, other: Workflow): Workflow {
  const places = new Map((other.stages ?? []).map(({ id, x, y }) => [id, { x, y }]));
  const { x, y } = inputOf(other);
  return {
    ...workflow,
    stages: (workflow.stages ?? []).map((stage) => ({ ...stage, ...places.get(stage.id) })),
    input: workflow.input && { ...workflow.input, x, y },
  };
}

/** The links without a cycle: one that returns to a stage it comes from is turned round. */
function edgesDown(workflow: Workflow, entryId: string): Edge[] {
  const ids = (workflow.stages ?? []).map((stage) => stage.id);
  const links = (workflow.links ?? []).filter(
    ({ fromStageId, toStageId }) =>
      fromStageId !== toStageId && ids.includes(fromStageId) && ids.includes(toStageId),
  );
  const edges = new Map<string, Edge>();
  const open = new Set<string>();
  const seen = new Set<string>();
  const visit = (id: string) => {
    seen.add(id);
    open.add(id);
    for (const link of links.filter((candidate) => candidate.fromStageId === id)) {
      const next = link.toStageId;
      const edge: Edge = open.has(next) ? [next, id] : [id, next];
      edges.set(edge.join(' '), edge);
      if (!seen.has(next)) {
        visit(next);
      }
    }
    open.delete(id);
  };
  for (const id of [entryId, ...ids]) {
    if (!seen.has(id)) {
      visit(id);
    }
  }
  return [...edges.values()];
}

/** The row of each stage: under the lowest of those that lead to it. */
function rowNumbers(stages: readonly Stage[], edges: readonly Edge[]): Map<string, number> {
  const numbers = new Map<string, number>();
  const numberOf = (id: string): number => {
    const known = numbers.get(id);
    if (known !== undefined) {
      return known;
    }
    const before = edges.filter(([, toId]) => toId === id).map(([fromId]) => numberOf(fromId));
    const number = Math.max(-1, ...before) + 1;
    numbers.set(id, number);
    return number;
  };
  stages.forEach((stage) => numberOf(stage.id));
  return numbers;
}

function orderedRows(stages: readonly Stage[], edges: readonly Edge[]): Cell[][] {
  const numbers = rowNumbers(stages, edges);
  const rows: Cell[][] = Array.from({ length: Math.max(...numbers.values()) + 1 }, () => []);
  const cells = new Map<string, Cell>();
  for (const stage of stages) {
    const cell: Cell = { stage, above: [], below: [] };
    cells.set(stage.id, cell);
    rows[numbers.get(stage.id)!].push(cell);
  }
  for (const [fromId, toId] of edges) {
    let last = cells.get(fromId)!;
    for (let number = numbers.get(fromId)! + 1; number < numbers.get(toId)!; number++) {
      const room: Cell = { above: [], below: [] };
      join(last, room);
      rows[number].push(room);
      last = room;
    }
    join(last, cells.get(toId)!);
  }
  for (let pass = 0; pass < ORDER_PASSES; pass++) {
    rows.forEach((row, index) => index > 0 && sortRow(row, rows[index - 1], 'above'));
    for (let index = rows.length - 2; index >= 0; index--) {
      sortRow(rows[index], rows[index + 1], 'below');
    }
  }
  return rows;
}

function join(above: Cell, below: Cell): void {
  above.below.push(below);
  below.above.push(above);
}

/** Orders a row as the cells of the next one it is linked to, from their middle. */
function sortRow(row: Cell[], next: readonly Cell[], side: 'above' | 'below'): void {
  const middle = (cells: readonly Cell[]) => (cells.length - 1) / 2;
  const wanted = new Map(
    row.map((cell, index) => {
      const linked = cell[side].map((other) => next.indexOf(other) - middle(next));
      const average = linked.reduce((sum, place) => sum + place, 0) / linked.length;
      return [cell, linked.length > 0 ? average : index - middle(row)];
    }),
  );
  row.sort((one, other) => wanted.get(one)! - wanted.get(other)!);
}
