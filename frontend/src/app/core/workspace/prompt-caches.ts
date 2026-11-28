import type { Task } from '@backend/domain';
import type { PromptCache } from '@backend/features/usage';

/** The warm prompt cache of one agent session. */
export interface AgentCache {
  taskId: string;
  terminalId: string;
  /** The title of the task, to name the agent in a list. */
  taskTitle: string;
  running: boolean;
  expiresAt: number;
  lifetimeMinutes: number;
}

/** The warm prompt caches of a project, the longest lasting first. */
export interface ProjectCache {
  agents: AgentCache[];
  /** The cache that lasts longest, shown on the project. */
  longest: AgentCache;
}

/** The caches still warm at a moment, with the title of their task. */
export function warmAgentCaches(
  tasks: readonly Task[],
  caches: readonly PromptCache[],
  now: number,
): AgentCache[] {
  const taskOf = new Map(tasks.map((task) => [task.id, task]));
  return caches
    .map((cache) => ({
      taskId: cache.taskId,
      terminalId: cache.terminalId,
      taskTitle: taskOf.get(cache.taskId)?.title ?? '',
      running: cache.running,
      expiresAt: new Date(cache.expiresAt).getTime(),
      lifetimeMinutes: cache.lifetimeMinutes,
    }))
    .filter((cache) => cache.expiresAt > now && taskOf.has(cache.taskId))
    .sort((first, second) => second.expiresAt - first.expiresAt);
}

/** Groups the warm caches of the agents by the project of their task. */
export function cachesByProject(
  tasks: readonly Task[],
  agents: readonly AgentCache[],
): Map<string, ProjectCache> {
  const projectOf = new Map(tasks.map((task) => [task.id, task.projectId]));
  const byProject = new Map<string, ProjectCache>();
  for (const agent of agents) {
    const projectId = projectOf.get(agent.taskId);
    if (!projectId) {
      continue;
    }
    const known = byProject.get(projectId);
    // The agents come longest lasting first: the first one is the longest.
    byProject.set(
      projectId,
      known ? { ...known, agents: [...known.agents, agent] } : { agents: [agent], longest: agent },
    );
  }
  return byProject;
}
