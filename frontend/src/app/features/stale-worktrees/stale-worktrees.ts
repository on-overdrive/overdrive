import { TaskKind, type Task } from '@backend/domain';
import type { Review } from '@backend/features/reviews';

/** How long after its pull request is merged a worktree counts as stale. */
export const STALE_AFTER_MILLISECONDS = 24 * 60 * 60 * 1000;

/** Long-lived branches, never offered for deletion whatever their pull requests. */
export const PROTECTED_BRANCHES: ReadonlySet<string> = new Set(['main', 'master', 'develop']);

/** Whether a branch is kept for good: a long-lived one, or the base branch of its project. */
export function isProtectedBranch(branch: string, baseBranch: string): boolean {
  return PROTECTED_BRANCHES.has(branch) || (baseBranch !== '' && branch === baseBranch);
}

/** When the pull request of a review was merged, or undefined. */
export function mergedAt(review: Review | undefined): number | undefined {
  const pullRequest = review?.pullRequest;
  if (pullRequest?.state !== 'merged' || !pullRequest.mergedAt) {
    return undefined;
  }
  const time = Date.parse(pullRequest.mergedAt);
  return Number.isNaN(time) ? undefined : time;
}

/**
 * The worktrees whose pull request was merged more than a day ago, merged
 * the longest ago first. The main workspace of a project never is one, nor a
 * worktree on a protected branch.
 */
export function staleTasks(
  tasks: Task[],
  reviewOf: (taskId: string) => Review | undefined,
  baseBranchOf: (projectId: string) => string,
  now: number,
): Task[] {
  return tasks
    .map((task) => ({ task, merged: mergedAt(reviewOf(task.id)) }))
    .filter(
      (entry): entry is { task: Task; merged: number } =>
        entry.task.kind === TaskKind.TaskKindWorktree &&
        !isProtectedBranch(entry.task.branch, baseBranchOf(entry.task.projectId)) &&
        entry.merged !== undefined &&
        now - entry.merged >= STALE_AFTER_MILLISECONDS,
    )
    .sort((first, second) => first.merged - second.merged)
    .map(({ task }) => task);
}
