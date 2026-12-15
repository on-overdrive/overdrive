import type { StaleBranch } from '@backend/features/sourcecontrol';

/** Days without a commit before a branch counts as stale, when not chosen. */
export const DEFAULT_STALE_DAYS = 30;

/** The stale branches of a project. */
export interface ProjectStaleBranches {
  projectId: string;
  branches: StaleBranch[];
}

/** Names a branch of a project for good: local and remote branches apart. */
export function branchKey(projectId: string, branch: StaleBranch): string {
  return [projectId, branch.remote, branch.name].join('\n');
}

/** The branch as git writes it: origin/feature for a remote one. */
export function branchLabel(branch: StaleBranch): string {
  return branch.remote ? `${branch.remote}/${branch.name}` : branch.name;
}

/** Whether some stale branch was neither kept by the user nor offered yet. */
export function hasNewStaleBranch(
  projects: ProjectStaleBranches[],
  dismissed: ReadonlySet<string>,
): boolean {
  return projects.some(({ projectId, branches }) =>
    branches.some((branch) => !dismissed.has(branchKey(projectId, branch))),
  );
}

/** Reads a number of days kept as text, or the default for anything else. */
export function readDays(stored: string | null): number {
  const days = Number(stored);
  return Number.isInteger(days) && days > 0 ? days : DEFAULT_STALE_DAYS;
}
