import type { Project, Task } from '@backend/domain';

/** Branches that live forever: sharing one says nothing about a change. */
const LONG_LIVED_BRANCHES = new Set(['main', 'master', 'develop', 'development', 'dev', 'trunk']);

/** A workspace of a branch group, with its project. */
export interface BranchMember {
  task: Task;
  project: Project;
  /** Whether its agent leads the tasks it started in other projects. */
  leads: boolean;
}

/** The workspaces of every project that have the same branch checked out: one change. */
export interface BranchGroup {
  branch: string;
  members: BranchMember[];
  /** Number of distinct projects; two or more make a change across projects. */
  projectCount: number;
  /** When a member last changed, to list active changes first. */
  updatedAt: number;
}

/**
 * Groups the workspaces by branch name, leaving out the long-lived branches
 * and the base branch of each project. Changes across projects come first,
 * then the most recently active. The lead of a change comes first in it.
 */
export function groupByBranch(tasks: Task[], projects: Project[]): BranchGroup[] {
  const projectsById = new Map(projects.map((project) => [project.id, project]));
  const leadIds = new Set(tasks.map((task) => task.leadTaskId).filter(Boolean));
  const groups = new Map<string, BranchGroup>();
  for (const task of tasks) {
    const project = projectsById.get(task.projectId);
    const branch = task.branch?.trim() ?? '';
    if (!project || !branch || LONG_LIVED_BRANCHES.has(branch) || branch === project.baseBranch) {
      continue;
    }
    const group = groups.get(branch) ?? { branch, members: [], projectCount: 0, updatedAt: 0 };
    group.members.push({ task, project, leads: leadIds.has(task.id) });
    group.updatedAt = Math.max(group.updatedAt, new Date(task.updatedAt).getTime() || 0);
    groups.set(branch, group);
  }
  for (const group of groups.values()) {
    group.projectCount = new Set(group.members.map((member) => member.project.id)).size;
    group.members.sort(
      (first, second) =>
        Number(second.leads) - Number(first.leads) ||
        first.project.name.localeCompare(second.project.name),
    );
  }
  return [...groups.values()].sort(
    (first, second) =>
      Number(second.projectCount > 1) - Number(first.projectCount > 1) ||
      second.updatedAt - first.updatedAt,
  );
}
