import type { Task } from '@backend/domain';
import type { PromptCache } from '@backend/features/usage';

/** The warm prompt cache of a project: the one that lasts longest among its workspaces. */
export interface ProjectCache {
  expiresAt: number;
  lifetimeMinutes: number;
  /** Warm workspaces of the project. */
  workspaces: number;
}

const MINUTE = 60_000;

/** Groups the warm caches of the workspaces by project. */
export function cachesByProject(
  tasks: readonly Task[],
  caches: readonly PromptCache[],
  now: number,
): Map<string, ProjectCache> {
  const projectOf = new Map(tasks.map((task) => [task.worktreePath, task.projectId]));
  const byProject = new Map<string, ProjectCache>();
  for (const cache of caches) {
    const projectId = projectOf.get(cache.worktreePath);
    const expiresAt = new Date(cache.expiresAt).getTime();
    if (!projectId || expiresAt <= now) {
      continue;
    }
    const known = byProject.get(projectId);
    byProject.set(projectId, {
      expiresAt: Math.max(expiresAt, known?.expiresAt ?? 0),
      lifetimeMinutes:
        known && known.expiresAt > expiresAt ? known.lifetimeMinutes : cache.lifetimeMinutes,
      workspaces: (known?.workspaces ?? 0) + 1,
    });
  }
  return byProject;
}

/** "58 min", "4 min", "< 1 min": what is left before the cache goes cold. */
export function remainingLabel(milliseconds: number): string {
  return milliseconds < MINUTE ? '< 1 min' : `${Math.floor(milliseconds / MINUTE)} min`;
}
