import { AgentWork } from '@backend/domain';
import type { TaskLabel, TokenHistory } from '@backend/features/usage';
import { dayKey } from './time-range';
import { sharesOf, type ShareTotal } from './token-history';

/** What a task used over a range. */
export interface TaskTotal extends ShareTotal {
  label: TaskLabel;
}

/** What the tasks that merged a pull request over a range cost. */
export interface MergedTotal {
  count: number;
  apiCost: number;
}

/** The tokens of each task since a day (every day when empty), the most used first. */
export function taskTotalsOf(history: TokenHistory, since: string): TaskTotal[] {
  const shares = (history.conversations ?? []).flatMap((share) => {
    const taskId = history.labels?.[share.key]?.taskId;
    return taskId && history.tasks?.[taskId] ? [{ ...share, key: taskId }] : [];
  });
  return sharesOf(shares, since).map((total) => ({
    ...total,
    label: history.tasks![total.key]!,
  }));
}

/**
 * The tasks whose pull request was merged since a day, with all they cost,
 * even before it. A task that only reviewed the pull request does not count.
 */
export function mergedTotalOf(history: TokenHistory, since: string): MergedTotal {
  const authoring = new Set(
    Object.values(history.labels ?? {})
      .filter((label) => label?.taskId && label.work !== AgentWork.AgentWorkReview)
      .map((label) => label!.taskId),
  );
  const merged = taskTotalsOf(history, '').filter(
    ({ key, label }) =>
      authoring.has(key) &&
      label.pullRequest &&
      dayKey(new Date(label.pullRequest.mergedAt)) >= since,
  );
  return {
    count: merged.length,
    apiCost: merged.reduce((sum, task) => sum + task.apiCost, 0),
  };
}
