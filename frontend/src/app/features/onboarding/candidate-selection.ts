import type { Candidate } from '@backend/features/onboarding';

const DAY = 24 * 60 * 60 * 1000;

/** How recent a folder is to be ticked at first. */
export const RECENT_DAYS = 30;

/** At most this many folders are ticked at first. */
export const MAXIMUM_PRESELECTED = 5;

/**
 * The folders ticked when the list shows: the git repositories agents
 * worked in lately, the most recent first. The user picks the rest.
 */
export function preselect(candidates: Candidate[], now = Date.now()): Set<string> {
  return new Set(
    candidates
      .filter(
        (candidate) => candidate.gitRepository && now - candidate.lastActiveAt < RECENT_DAYS * DAY,
      )
      .sort((first, second) => second.lastActiveAt - first.lastActiveAt)
      .slice(0, MAXIMUM_PRESELECTED)
      .map((candidate) => candidate.path),
  );
}
