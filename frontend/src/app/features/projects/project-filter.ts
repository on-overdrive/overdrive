import { TaskKind, TaskStatus, type Project, type Task } from '@backend/domain';

/** Which projects the sidebar lists. */
export type ProjectShow = 'all' | 'active' | 'withWorktrees' | 'pinned';

/** The order of the projects in the sidebar; pinned projects always come first. */
export type ProjectSort = 'custom' | 'name' | 'recent' | 'worktrees';

export interface ProjectFilter {
  /** Text the name or the folder of a project contains, case ignored. */
  text: string;
  show: ProjectShow;
  sort: ProjectSort;
}

export const DEFAULT_PROJECT_FILTER: ProjectFilter = { text: '', show: 'all', sort: 'custom' };

/** Statuses of a workspace whose agent is at work or waits for the user. */
const ACTIVE_STATUSES = new Set<TaskStatus>([
  TaskStatus.TaskStatusCreating,
  TaskStatus.TaskStatusRunning,
  TaskStatus.TaskStatusWaitingForInput,
]);

/** The projects to list, in their order, given their workspaces. */
export function filterProjects(
  projects: Project[],
  tasks: Task[],
  filter: ProjectFilter,
): Project[] {
  const tasksByProject = new Map<string, Task[]>();
  for (const task of tasks) {
    tasksByProject.set(task.projectId, [...(tasksByProject.get(task.projectId) ?? []), task]);
  }
  const text = filter.text.trim().toLocaleLowerCase();
  const kept = projects.filter((project) => {
    const projectTasks = tasksByProject.get(project.id) ?? [];
    const matches =
      !text ||
      project.name.toLocaleLowerCase().includes(text) ||
      project.path.toLocaleLowerCase().includes(text);
    return matches && shown(project, projectTasks, filter.show);
  });
  const compare = comparator(filter.sort, tasksByProject);
  return [...kept].sort(
    (first, second) => Number(second.pinned) - Number(first.pinned) || compare(first, second),
  );
}

/** Whether a filter hides some projects. */
export function filtering(filter: ProjectFilter): boolean {
  return filter.text.trim() !== '' || filter.show !== 'all';
}

function shown(project: Project, tasks: Task[], show: ProjectShow): boolean {
  switch (show) {
    case 'active':
      return tasks.some((task) => ACTIVE_STATUSES.has(task.status));
    case 'withWorktrees':
      return tasks.some((task) => task.kind !== TaskKind.TaskKindMain);
    case 'pinned':
      return project.pinned;
    default:
      return true;
  }
}

function comparator(
  sort: ProjectSort,
  tasksByProject: Map<string, Task[]>,
): (first: Project, second: Project) => number {
  const worktreeCount = (project: Project) =>
    (tasksByProject.get(project.id) ?? []).filter((task) => task.kind !== TaskKind.TaskKindMain)
      .length;
  const lastActivity = (project: Project) =>
    Math.max(
      Date.parse(project.createdAt) || 0,
      ...(tasksByProject.get(project.id) ?? []).map((task) => Date.parse(task.updatedAt) || 0),
    );
  switch (sort) {
    case 'name':
      return (first, second) =>
        first.name.localeCompare(second.name, undefined, { sensitivity: 'base' });
    case 'recent':
      return (first, second) => lastActivity(second) - lastActivity(first);
    case 'worktrees':
      return (first, second) => worktreeCount(second) - worktreeCount(first);
    default:
      return (first, second) => first.position - second.position;
  }
}
