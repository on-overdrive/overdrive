import { TaskKind, type Project, type Task, type TerminalLayout } from '@backend/domain';

/** A tab of a workspace, which Ctrl+Tab can go to. */
export interface TabStop {
  taskId: string;
  tabId: string;
}

/**
 * The tasks of the projects in the order of the sidebar: project after
 * project, the main workspace before the worktrees.
 */
export function sidebarTasks(projects: Project[], tasks: Task[]): Task[] {
  return projects.flatMap((project) => {
    const ofProject = tasks.filter((task) => task.projectId === project.id);
    return [
      ...ofProject.filter((task) => task.kind === TaskKind.TaskKindMain),
      ...ofProject.filter((task) => task.kind !== TaskKind.TaskKindMain),
    ];
  });
}

/** Every open tab in the order of the sidebar, the tabs of each task in their order. */
export function tabStops(
  projects: Project[],
  tasks: Task[],
  layouts: Record<string, TerminalLayout>,
): TabStop[] {
  return sidebarTasks(projects, tasks).flatMap((task) =>
    (layouts[task.id]?.tabs ?? []).map((tab) => ({ taskId: task.id, tabId: tab.id })),
  );
}

/**
 * The tab after or before the current one, going round. Away from any tab,
 * the next one is the first of the current workspace or after it.
 */
export function siblingStop(
  stops: TabStop[],
  current: TabStop,
  offset: number,
): TabStop | undefined {
  if (stops.length === 0) {
    return undefined;
  }
  let index = stops.findIndex(
    (stop) => stop.taskId === current.taskId && stop.tabId === current.tabId,
  );
  if (index < 0) {
    const firstOfTask = stops.findIndex((stop) => stop.taskId === current.taskId);
    if (firstOfTask >= 0) {
      return stops[firstOfTask];
    }
    index = offset > 0 ? -1 : 0;
  }
  return stops[(index + offset + stops.length) % stops.length];
}
