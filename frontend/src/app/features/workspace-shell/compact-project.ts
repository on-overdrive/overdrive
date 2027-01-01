import type { Project, ProjectGroup, Task } from '@backend/domain';

/** A project of the compact sidebar, with its main branch and its worktrees. */
export interface CompactProject {
  project: Project;
  main: Task | undefined;
  worktrees: Task[];
}

/** A row of the compact sidebar: a project alone, or the projects of a group. */
export interface CompactRow {
  id: string;
  group?: ProjectGroup;
  color: string;
  members: CompactProject[];
}
