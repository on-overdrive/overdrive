import type { Stage, Workflow } from '@backend/features/workflows';
import { entryStage } from './factory-task';
import { STAGE_HEIGHT, type StageBox } from './graph-geometry';
import { layoutCost, type LayoutLink } from './layout-cost';
import { INPUT_ID, inputOf, withInput } from './workflow-input';
import { COLUMN_STEP, ROW_STEP } from './workflow-templates';

/** The space between two rows, for the links and their conditions. */
const ROW_GAP = ROW_STEP - STAGE_HEIGHT;
/** Columns and rows to try beyond the smallest square that holds the stages. */
const SPARE_CELLS = 1;
/** The search starts over a few times, as one can stop at a layout that is only the best around. */
const SEARCHES = 10;
const STEPS_PER_STAGE = 250;
const MAXIMUM_STEPS = 3000;
/** How much worse a layout the search goes through, at first and at last. */
const FIRST_HEAT = 1000;
const LAST_HEAT = 10;

/** Where a box is, in columns and rows. */
interface Cell {
  column: number;
  row: number;
}

/** What a layout costs, or a part of it once over the limit. */
type CostOf = (cells: readonly Cell[], limit?: number) => number;

/** What to place: the stages then the input, with their links. */
interface Graph {
  heights: number[];
  links: LayoutLink[];
}

/**
 * Arranges the stages and the input so that no link goes behind a stage, that
 * the fewest cross, then that the whole takes the least room. The stage new
 * tasks enter by stays in place. The same workflow always gives the same layout.
 */
export function arranged(workflow: Workflow, heightOf: (stage: Stage) => number): Workflow {
  const stages = workflow.stages ?? [];
  const entry = entryStage(workflow);
  if (!entry) {
    return workflow;
  }
  const graph: Graph = {
    heights: [...stages.map(heightOf), STAGE_HEIGHT],
    links: layoutLinks(workflow, entry.id),
  };
  const boxes = boxesOf(bestCells(graph), graph.heights);
  const origin = boxes[stages.indexOf(entry)];
  const places = boxes.map((box) => ({
    x: Math.round(entry.x + box.x - origin.x),
    y: Math.round(entry.y + box.y - origin.y),
  }));
  const placed = {
    ...workflow,
    stages: stages.map((stage, index) => ({ ...stage, ...places[index] })),
  };
  return withInput(placed, places[stages.length]);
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

/** The links of a workflow and that of its input, which comes after the stages. */
export function layoutLinks(workflow: Workflow, entryId: string): LayoutLink[] {
  const ids = [...(workflow.stages ?? []).map((stage) => stage.id), INPUT_ID];
  const links = [
    { fromStageId: INPUT_ID, toStageId: entryId, condition: '' },
    ...(workflow.links ?? []),
  ]
    .map(({ fromStageId, toStageId, condition }) => ({
      from: ids.indexOf(fromStageId),
      to: ids.indexOf(toStageId),
      condition,
    }))
    .filter(({ from, to }) => from >= 0 && to >= 0 && from !== to);
  const back = backLinks(links, ids.length);
  return links.map((link) => ({
    ...link,
    back: back.has(link),
    paired: links.some((other) => other.from === link.to && other.to === link.from),
  }));
}

/** The links that return to a stage the work comes from, followed from the input. */
function backLinks<Link extends { from: number; to: number }>(
  links: readonly Link[],
  count: number,
): Set<Link> {
  const back = new Set<Link>();
  const open = new Set<number>();
  const seen = new Set<number>();
  const visit = (index: number) => {
    seen.add(index);
    open.add(index);
    for (const link of links.filter((candidate) => candidate.from === index)) {
      if (open.has(link.to)) {
        back.add(link);
      } else if (!seen.has(link.to)) {
        visit(link.to);
      }
    }
    open.delete(index);
  };
  // The input is the last one.
  for (let index = count - 1; index >= 0; index--) {
    if (!seen.has(index)) {
      visit(index);
    }
  }
  return back;
}

/** The boxes of the cells, without the columns and the rows nothing is in. */
function boxesOf(cells: readonly Cell[], heights: readonly number[]): StageBox[] {
  const used = (values: number[]) => [...new Set(values)].sort((one, other) => one - other);
  const columns = used(cells.map((cell) => cell.column));
  const tops = new Map<number, number>();
  let top = 0;
  for (const row of used(cells.map((cell) => cell.row))) {
    tops.set(row, top);
    top += Math.max(...heights.filter((_, index) => cells[index].row === row)) + ROW_GAP;
  }
  return cells.map((cell, index) => ({
    id: '',
    x: columns.indexOf(cell.column) * COLUMN_STEP,
    y: tops.get(cell.row)!,
    height: heights[index],
  }));
}

/** Searches by moving a box, or exchanging two, and going through worse layouts less and less. */
function bestCells({ heights, links }: Graph): Cell[] {
  const count = heights.length;
  const size = Math.ceil(Math.sqrt(count)) + SPARE_CELLS;
  const costOf: CostOf = (cells, limit) => layoutCost(boxesOf(cells, heights), links, limit);
  const random = randomNumbers();
  const steps = Math.min(STEPS_PER_STAGE * count, MAXIMUM_STEPS);
  let best: { cells: Cell[]; cost: number } | undefined;
  for (let search = 0; search < SEARCHES; search++) {
    let cells = shuffledCells(size, random).slice(0, count);
    let cost = costOf(cells);
    for (let step = 0; step < steps; step++) {
      const heat = FIRST_HEAT * (LAST_HEAT / FIRST_HEAT) ** (step / steps);
      const cell = {
        column: Math.floor(random() * size),
        row: Math.floor(random() * size),
      };
      const next = withBoxIn(cells, Math.floor(random() * count), cell);
      // How much worse the next one may be is drawn first: most are given up early.
      const limit = cost - heat * Math.log(random());
      const nextCost = costOf(next, limit);
      if (nextCost <= limit) {
        [cells, cost] = [next, nextCost];
      }
    }
    const found = refined(cells, size, costOf);
    if (!best || found.cost < best.cost) {
      best = found;
    }
  }
  return best!.cells;
}

/** Makes every change that improves a layout, until none does. */
function refined(start: Cell[], size: number, costOf: CostOf) {
  let [cells, cost] = [start, costOf(start)];
  let improved = true;
  while (improved) {
    improved = false;
    for (let index = 0; index < cells.length; index++) {
      for (let position = 0; position < size * size; position++) {
        const cell = { column: position % size, row: Math.floor(position / size) };
        const next = withBoxIn(cells, index, cell);
        const nextCost = costOf(next, cost);
        if (nextCost < cost) {
          [cells, cost, improved] = [next, nextCost, true];
        }
      }
    }
  }
  return { cells, cost };
}

/** Moves a box to a cell; the one that was there takes its place. */
function withBoxIn(cells: readonly Cell[], index: number, cell: Cell): Cell[] {
  return cells.map((current, position) => {
    if (position === index) {
      return cell;
    }
    return current.column === cell.column && current.row === cell.row ? cells[index] : current;
  });
}

function shuffledCells(size: number, random: () => number): Cell[] {
  return Array.from({ length: size * size }, (_, position) => ({
    cell: { column: position % size, row: Math.floor(position / size) },
    order: random(),
  }))
    .sort((one, other) => one.order - other.order)
    .map(({ cell }) => cell);
}

/** Numbers from 0 to 1 that follow the same course each time, for the same layout each time. */
function randomNumbers(): () => number {
  let state = 1;
  return () => {
    state = (state * 48_271) % 2_147_483_647;
    return state / 2_147_483_647;
  };
}
