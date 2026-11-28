import { describe, expect, it } from 'vitest';
import type { Task } from '@backend/domain';
import type { PromptCache } from '@backend/features/usage';
import { cachesByProject, remainingLabel } from './prompt-caches';

const NOW = Date.parse('2026-11-28T10:00:00Z');
const task = (worktreePath: string, projectId: string) =>
  ({ worktreePath, projectId }) as unknown as Task;
const cache = (worktreePath: string, expiresAt: string, lifetimeMinutes: number) =>
  ({ worktreePath, expiresAt, lifetimeMinutes }) as PromptCache;

describe('cachesByProject', () => {
  it('keeps the cache that lasts longest in each project', () => {
    const caches = cachesByProject(
      [task('/api/main', 'api'), task('/api/login', 'api'), task('/web', 'web')],
      [
        cache('/api/main', '2026-11-28T10:03:00Z', 5),
        cache('/api/login', '2026-11-28T10:40:00Z', 60),
        cache('/web', '2026-11-28T09:59:00Z', 5),
      ],
      NOW,
    );
    expect(caches.get('api')).toEqual({
      expiresAt: Date.parse('2026-11-28T10:40:00Z'),
      lifetimeMinutes: 60,
      workspaces: 2,
    });
    expect(caches.has('web')).toBe(false);
  });
});

describe('remainingLabel', () => {
  it('counts whole minutes', () => {
    expect(remainingLabel(4 * 60_000 + 59_000)).toBe('4 min');
    expect(remainingLabel(30_000)).toBe('< 1 min');
  });
});
