export type DiskReaction = 'none' | 'reload' | 'changedBanner' | 'deletedBanner';

/** What to do when the file on disk has this version; an empty one means the file is gone. */
export function reactionToDiskVersion(
  state: { version: string; dirty: boolean },
  diskVersion: string,
): DiskReaction {
  if (diskVersion === state.version) {
    return 'none';
  }
  if (diskVersion === '') {
    return 'deletedBanner';
  }
  return state.dirty ? 'changedBanner' : 'reload';
}
