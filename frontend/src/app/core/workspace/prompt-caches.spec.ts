import { describe, expect, it } from 'vitest';
import type { Task } from '@backend/domain';
import type { PromptCache } from '@backend/features/usage';
import { cachesByTask, warmAgentCaches } from './prompt-caches';

const NOW = Date.parse('2026-11-28T10:00:00Z');
const task = (id: string, projectId: string) =>
  ({ id, projectId, title: `Task ${id}` }) as unknown as Task;
const cache = (taskId: string, terminalId: string, expiresAt: string, lifetimeMinutes: number) =>
  ({ taskId, terminalId, expiresAt, lifetimeMinutes, running: true }) as PromptCache;

describe('prompt caches', () => {
  const tasks = [task('login', 'api'), task('search', 'api'), task('home', 'web')];
  const agents = warmAgentCaches(
    tasks,
    [
      cache('login', 'agent-1', '2026-11-28T10:03:00Z', 5),
      cache('login', 'agent-2', '2026-11-28T10:40:00Z', 60),
      cache('home', 'agent-3', '2026-11-28T09:59:00Z', 5),
      cache('removed', 'agent-4', '2026-11-28T10:30:00Z', 60),
    ],
    NOW,
  );

  it('keeps each warm agent of a known task, the longest lasting first', () => {
    expect(agents.map((agent) => agent.terminalId)).toEqual(['agent-2', 'agent-1']);
    expect(agents[0].taskTitle).toBe('Task login');
  });

  it('lists the agents of each task and shows the longest lasting one', () => {
    const byTask = cachesByTask(agents);
    expect(byTask.get('login')?.longest.terminalId).toBe('agent-2');
    expect(byTask.get('login')?.agents.length).toBe(2);
    expect(byTask.has('search')).toBe(false);
    expect(byTask.has('home')).toBe(false);
  });
});
