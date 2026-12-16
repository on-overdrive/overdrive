import { describe, expect, it } from 'vitest';
import type { CLIUpdate } from '@backend/features/agents';
import { announce, unannouncedUpdates } from './agent-updates';

function update(identifier: string, latestVersion: string, updateAvailable = true): CLIUpdate {
  return {
    identifier,
    displayName: identifier,
    installedVersion: '1.0.0',
    latestVersion,
    updateAvailable,
    updateCommand: `${identifier} update`,
  };
}

describe('unannouncedUpdates', () => {
  it('announces a version once, and the next one again', () => {
    const updates = [update('claude-code', '2.1.349')];
    expect(unannouncedUpdates(updates, {})).toEqual(updates);

    const announced = announce({}, updates);
    expect(unannouncedUpdates(updates, announced)).toEqual([]);
    expect(unannouncedUpdates([update('claude-code', '2.1.350')], announced)).toHaveLength(1);
  });

  it('says nothing of an agent that is up to date', () => {
    expect(unannouncedUpdates([update('codex', '0.80.0', false)], {})).toEqual([]);
  });
});
