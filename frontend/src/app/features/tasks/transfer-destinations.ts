import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import type { SelectMenuOption } from '@shared/select-menu/select-menu';

/** The names of the two worktrees that go by no title, already translated. */
export interface DestinationNames {
  current: string;
  projectFolder: string;
}

/**
 * The worktrees a session can go to: its own first, then the project folder
 * and the other tasks of the project whose worktree is ready.
 */
export function transferDestinations(
  tasks: readonly Task[],
  sourceId: string,
  names: DestinationNames,
): SelectMenuOption<string>[] {
  const source = tasks.find((task) => task.id === sourceId);
  const others = tasks.filter(
    (task) =>
      task.id !== sourceId &&
      task.projectId === source?.projectId &&
      task.worktreePath !== '' &&
      // Two conversations with a bot share its folder.
      task.worktreePath !== source?.worktreePath &&
      task.status !== TaskStatus.TaskStatusCreating,
  );
  const isMain = (task: Task) => task.kind === TaskKind.TaskKindMain;
  return [
    { value: sourceId, label: withBranch(names.current, source?.branch) },
    ...others
      .filter(isMain)
      .map((task) => ({ value: task.id, label: withBranch(names.projectFolder, task.branch) })),
    ...others
      .filter((task) => !isMain(task))
      .map((task) => ({ value: task.id, label: withBranch(task.title, task.branch) })),
  ];
}

function withBranch(name: string, branch = ''): string {
  return branch && branch !== name ? `${name} · ${branch}` : name;
}
