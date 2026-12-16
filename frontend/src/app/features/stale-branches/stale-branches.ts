import type { StaleBranch } from '@backend/features/sourcecontrol';

/** Days without a commit before a branch counts as stale, when not chosen. */
export const DEFAULT_STALE_DAYS = 30;

/** Branches never offered, whatever the settings: the backend refuses them too. */
export const ALWAYS_KEPT_BRANCHES = ['main', 'master', 'develop'] as const;

/** The branches kept until the user changes it: long-lived ones of common flows. */
export const DEFAULT_KEPT_PATTERNS = ['release/*', 'hotfix/*', 'staging', 'production'];

/** The stale branches of a project. */
export interface ProjectStaleBranches {
  projectId: string;
  branches: StaleBranch[];
}

/** A stale branch with its project, as selected or deleted. */
export interface ProjectBranch {
  projectId: string;
  branch: StaleBranch;
}

/**
 * What deleting a branch loses: nothing when merged, nothing kept elsewhere
 * when its commits are on another branch, its commits when it holds the
 * only copy.
 */
export type BranchRisk = 'merged' | 'keptElsewhere' | 'onlyCopy';

export function riskOf(branch: StaleBranch): BranchRisk {
  if (branch.merged) {
    return 'merged';
  }
  return branch.onlyHere ? 'onlyCopy' : 'keptElsewhere';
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

/**
 * Whether a branch name matches a kept pattern, where a star stands for any
 * characters, slashes included: the backend reads them the same way.
 */
export function matchesPattern(pattern: string, name: string): boolean {
  const trimmed = pattern.trim();
  if (!trimmed) {
    return false;
  }
  const expression = trimmed
    .split('*')
    .map((part) => part.replace(/[.+?^${}()|[\]\\]/g, '\\$&'))
    .join('.*');
  return new RegExp(`^${expression}$`).test(name);
}

/** A pattern as typed, cleaned up; empty when it holds nothing to keep. */
export function cleanPattern(typed: string): string {
  return typed
    .trim()
    .replace(/\s+/g, '')
    .replace(/^\/+|\/+$/g, '');
}

/** What the list of stale branches shows. */
export interface BranchFilter {
  query: string;
  status: 'all' | 'merged' | 'unmerged';
  location: 'all' | 'local' | 'remote';
  projectId: string;
}

export const NO_FILTER: BranchFilter = { query: '', status: 'all', location: 'all', projectId: '' };

/** The branches the filter lets through, by project; projects left empty go. */
export function filterBranches(
  projects: ProjectStaleBranches[],
  filter: BranchFilter,
): ProjectStaleBranches[] {
  const query = filter.query.trim().toLowerCase();
  return projects
    .filter((project) => !filter.projectId || project.projectId === filter.projectId)
    .map((project) => ({
      ...project,
      branches: project.branches.filter(
        (branch) =>
          (filter.status === 'all' || (filter.status === 'merged') === branch.merged) &&
          (filter.location === 'all' || (filter.location === 'remote') === !!branch.remote) &&
          (!query ||
            branchLabel(branch).toLowerCase().includes(query) ||
            branch.subject.toLowerCase().includes(query) ||
            branch.author.toLowerCase().includes(query)),
      ),
    }))
    .filter((project) => project.branches.length > 0);
}

/** What deleting a selection does, counted for the review before it. */
export interface DeletionSummary {
  merged: number;
  keptElsewhere: number;
  onlyCopy: ProjectBranch[];
  remote: ProjectBranch[];
}

export function summarize(selected: ProjectBranch[]): DeletionSummary {
  return {
    merged: selected.filter(({ branch }) => riskOf(branch) === 'merged').length,
    keptElsewhere: selected.filter(({ branch }) => riskOf(branch) === 'keptElsewhere').length,
    onlyCopy: selected.filter(({ branch }) => riskOf(branch) === 'onlyCopy'),
    remote: selected.filter(({ branch }) => !!branch.remote),
  };
}

/**
 * Whether a selection needs a second look before it goes: anything but
 * merged local branches, which lose nothing and are deleted at once.
 */
export function needsReview(selected: ProjectBranch[]): boolean {
  return selected.some(({ branch }) => !branch.merged || !!branch.remote);
}
