import type { StateLook } from '@shared/review-states';

/** How the state of one reviewer looks. */
export const REVIEWER_LOOKS: Record<string, StateLook> = {
  approved: { icon: 'passed', color: 'var(--color-success)', label: 'Approved' },
  changesRequested: { icon: 'failed', color: 'var(--color-danger)', label: 'Changes requested' },
  commented: { icon: 'edit', color: 'var(--color-info)', label: 'Commented' },
  requested: { icon: 'pending', color: 'var(--color-text-subtle)', label: 'Review requested' },
  none: { icon: 'pending', color: 'var(--color-text-subtle)', label: 'No review' },
};

/** How the decision of all the reviewers looks. */
export const DECISION_LOOKS: Record<string, StateLook> = {
  approved: { icon: 'passed', color: 'var(--color-success)', label: 'Approved' },
  changesRequested: { icon: 'failed', color: 'var(--color-danger)', label: 'Changes requested' },
  commented: { icon: 'edit', color: 'var(--color-info)', label: 'Commented' },
  waiting: { icon: 'pending', color: 'var(--color-text-muted)', label: 'No review yet' },
};

/** What the latest feedback was, as a sentence. */
export const FEEDBACK_SENTENCES: Record<string, string> = {
  approved: '{author} approved',
  changesRequested: '{author} requested changes',
  commented: '{author} reviewed',
  comment: '{author} commented',
};
