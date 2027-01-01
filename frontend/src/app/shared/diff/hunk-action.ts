import type { Hunk } from '@backend/domain';
import type { IconName } from '@shared/icon/icon';

/** What can be done with one hunk of a diff. */
export type HunkActionKind = 'stage' | 'unstage' | 'discard';

/** A hunk action chosen by the user. */
export interface HunkAction {
  kind: HunkActionKind;
  path: string;
  hunk: Hunk;
}

/** The icon and label of each hunk action. */
export const HUNK_ACTION_PRESENTATION: Record<HunkActionKind, { icon: IconName; label: string }> = {
  stage: { icon: 'plus', label: 'Stage this hunk' },
  unstage: { icon: 'minus', label: 'Unstage this hunk' },
  discard: { icon: 'discard', label: 'Discard this hunk' },
};
