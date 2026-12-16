import type { Project } from '@backend/domain';
import type { WorktreeHooks } from '@backend/features/tasks';

/**
 * Whether to offer a new project a worktree hook: not when it has one of its
 * own already, nor when its repository brings its setup script.
 */
export function needsHook(hooks: WorktreeHooks, projectId: string): boolean {
  return !hooks.projects?.[projectId]?.trim() && !hooks.repositoryScripts?.[projectId]?.trim();
}

/** The other projects whose own hook can be copied, in the order given. */
export function hookSources(
  hooks: WorktreeHooks,
  projects: readonly Project[],
  projectId: string,
): Project[] {
  return projects.filter(
    (project) => project.id !== projectId && !!hooks.projects?.[project.id]?.trim(),
  );
}
