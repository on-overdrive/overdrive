import type { Project } from '@backend/domain';
import type { StartPoint } from '@backend/features/tasks';
import { Service as WorktreesService } from '@backend/features/worktrees';
import type { AgentsStore } from '@core/workspace/agents-store';
import type { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { branchNameFor } from './branch-naming';
import { rememberedBranchPrefix, rememberedStartPoint } from './new-task-preferences';

/** Branches a new task usually starts from, in order of preference. */
const USUAL_START_POINTS = ['develop', 'origin/develop'];

/** The last start point of the project, else develop, else the base branch. */
export function defaultStartPoint(project: Project, branchNames: readonly string[]): string {
  const remembered = rememberedStartPoint(project.id);
  if (remembered && (branchNames.length === 0 || branchNames.includes(remembered))) {
    return remembered;
  }
  return USUAL_START_POINTS.find((name) => branchNames.includes(name)) ?? project.baseBranch;
}

/** The base branch falls back to its remote when it has no local copy. */
export function startPointOf(project: Project, name: string): StartPoint {
  return name === project.baseBranch
    ? { kind: 'base', value: '' }
    : { kind: 'revision', value: name };
}

/** The new branch of a task nobody chose the branch of. */
export async function defaultBranch(
  project: Project,
  title: string,
): Promise<{ startPoint: StartPoint; branchName: string; startedFrom: string }> {
  const branches = (await WorktreesService.Branches(project.path)) ?? [];
  const startedFrom = defaultStartPoint(
    project,
    branches.map((branch) => branch.name),
  );
  return {
    startedFrom,
    startPoint: startPointOf(project, startedFrom),
    branchName: branchNameFor(title, rememberedBranchPrefix(project.id)),
  };
}

/** The agent a task is offered, such as that of its stage in the factory, when it can start. */
export function offeredProvider(agents: AgentsStore, offered: string | undefined): string {
  return agents.usable().some((provider) => provider.identifier === offered)
    ? offered!
    : agents.defaultProvider();
}

/** The default profile, unless it disappeared since it was chosen. */
export function offeredProfile(profiles: ContextProfilesStore): string {
  const identifier = profiles.defaultIdentifier();
  return profiles.profiles().some((profile) => profile.identifier === identifier) ? identifier : '';
}
