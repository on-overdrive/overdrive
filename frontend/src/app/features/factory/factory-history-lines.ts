import type { PastEvent, PastLine, Workflow } from '@backend/features/workflows';
import { wordsOf, type EventWords } from './history-lines';

/** A line of the history of the factory: what happened to one of its tasks. */
export interface FactoryHistoryLine extends EventWords {
  /** The same while what the line tells goes on repeating. */
  id: string;
  taskId: string;
  workflowId: string;
  /** The provider of the agent the task had then; empty when unknown. */
  agent: string;
  /** When it happened last. */
  at: string;
  /** What it tells, the last thing first. */
  events: PastEvent[];
  /** Whether it unfolds: it has more to tell. */
  detailed: boolean;
  /** Whether the search found one of its reports. */
  reported: boolean;
}

export function factoryHistoryLine(
  { taskId, kind, events, detailed, reported }: PastLine,
  workflows: readonly Workflow[],
): FactoryHistoryLine {
  const told = events ?? [];
  return {
    ...wordsOf(kind, workflows),
    id: `${taskId} ${told.at(-1)?.id}`,
    taskId,
    workflowId: kind.workflowId,
    agent: kind.agent,
    at: told[0]?.movedAt ?? '',
    events: told,
    detailed: detailed || told.length > 1 || told.some(({ files }) => !!files?.length),
    reported,
  };
}
