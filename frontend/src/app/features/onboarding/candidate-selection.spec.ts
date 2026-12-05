import { describe, expect, it } from 'vitest';
import type { Candidate } from '@backend/features/onboarding';
import { MAXIMUM_PRESELECTED, preselect } from './candidate-selection';

const NOW = Date.UTC(2026, 11, 5);
const DAY = 24 * 60 * 60 * 1000;

function candidate(path: string, daysAgo: number, gitRepository = true): Candidate {
  return {
    path,
    name: path,
    gitRepository,
    agents: ['claude-code'],
    sessions: 1,
    resumable: 1,
    lastActiveAt: NOW - daysAgo * DAY,
  };
}

describe('preselect', () => {
  it('ticks the git repositories worked in lately', () => {
    const selected = preselect(
      [candidate('recent', 2), candidate('old', 90), candidate('plain', 1, false)],
      NOW,
    );
    expect([...selected]).toEqual(['recent']);
  });

  it('ticks only the most recent ones', () => {
    const candidates = Array.from({ length: 8 }, (_, index) => candidate(`p${index}`, 8 - index));
    const selected = preselect(candidates, NOW);
    expect(selected.size).toBe(MAXIMUM_PRESELECTED);
    expect(selected.has('p7')).toBe(true);
    expect(selected.has('p0')).toBe(false);
  });
});
