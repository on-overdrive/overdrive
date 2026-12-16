import type { CLIUpdate } from '@backend/features/agents';

/** The updates not announced yet: a new latest version of an agent. */
export function unannouncedUpdates(
  updates: CLIUpdate[],
  announced: Readonly<Record<string, string>>,
): CLIUpdate[] {
  return updates.filter(
    (update) => update.updateAvailable && announced[update.identifier] !== update.latestVersion,
  );
}

/** Notes the latest version of each agent with an update, as announced. */
export function announce(
  announced: Readonly<Record<string, string>>,
  updates: CLIUpdate[],
): Record<string, string> {
  const next = { ...announced };
  for (const update of updates) {
    next[update.identifier] = update.latestVersion;
  }
  return next;
}
