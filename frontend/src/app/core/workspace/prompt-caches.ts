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

/** The warm prompt caches of a task, the longest lasting first. */
export interface TaskCache {
  agents: AgentCache[];
  /** The cache that lasts longest, shown on the task. */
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

/** Groups the warm caches of the agents by their task. */
export function cachesByTask(agents: readonly AgentCache[]): Map<string, TaskCache> {
  const byTask = new Map<string, TaskCache>();
  for (const agent of agents) {
    const known = byTask.get(agent.taskId);
    // The agents come longest lasting first: the first one is the longest.
    byTask.set(
      agent.taskId,
      known ? { ...known, agents: [...known.agents, agent] } : { agents: [agent], longest: agent },
    );
  }
  return byTask;
}
