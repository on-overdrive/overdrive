import type { PastMove, TaskMove, Workflow } from '@backend/features/workflows';
import { historyLines, type HistoryLine } from './history-lines';

/** A line of the history of the factory: what happened to one of its tasks. */
export interface FactoryHistoryLine extends HistoryLine {
  /** The same while what the line tells goes on repeating. */
  id: string;
  taskId: string;
  workflowId: string;
  /** When it happened last. */
  at: string;
  /** Whether it unfolds: it has more to tell. */
  detailed: boolean;
}

/**
 * Tells the history of several tasks, the last things first. What repeats in a
 * task is one line, even when other tasks moved meanwhile.
 */
export function factoryHistoryLines(
  past: readonly PastMove[],
  workflows: readonly Workflow[],
): FactoryHistoryLine[] {
  const byTask = new Map<string, TaskMove[]>();
  for (const { taskId, move } of past) {
    byTask.set(taskId, [move, ...(byTask.get(taskId) ?? [])]);
  }
  const detailed = new Set(past.filter((each) => each.detailed).map(({ move }) => move.id));
  return [...byTask]
    .flatMap(([taskId, moves]) =>
      historyLines(moves, workflows).map((line) => ({
        ...line,
        id: `${taskId} ${line.moves.at(-1)!.id}`,
        taskId,
        workflowId: line.moves[0].workflowId,
        at: line.moves[0].movedAt,
        detailed: line.moves.length > 1 || hasDetails(line.moves, detailed),
      })),
    )
    .sort((one, other) => Date.parse(other.at) - Date.parse(one.at));
}

function hasDetails(moves: readonly TaskMove[], detailed: ReadonlySet<number>): boolean {
  return moves.some((move) => detailed.has(move.id) || (move.base?.files ?? []).length > 0);
}
