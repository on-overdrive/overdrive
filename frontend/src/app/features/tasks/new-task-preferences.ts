/**
 * What the new task dialog remembers for each project: the branch new tasks
 * start from and the prefix of their branch names. It lives in the browser
 * storage and is only a convenience.
 */
const START_POINT_KEY = 'overdrive.newTask.startPoint.';
const BRANCH_PREFIX_KEY = 'overdrive.newTask.branchPrefix.';

export function rememberedStartPoint(projectId: string): string {
  return read(START_POINT_KEY + projectId);
}

export function rememberedBranchPrefix(projectId: string): string {
  return read(BRANCH_PREFIX_KEY + projectId);
}

export function rememberNewTask(projectId: string, startPoint: string, branchPrefix: string): void {
  try {
    localStorage.setItem(START_POINT_KEY + projectId, startPoint);
    localStorage.setItem(BRANCH_PREFIX_KEY + projectId, branchPrefix);
  } catch {
    // The choices apply to this session only.
  }
}

function read(key: string): string {
  try {
    return localStorage.getItem(key) ?? '';
  } catch {
    return '';
  }
}
