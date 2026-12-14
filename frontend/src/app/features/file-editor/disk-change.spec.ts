import { reactionToDiskVersion } from './disk-change';

describe('reactionToDiskVersion', () => {
  it('does nothing when the version is the same', () => {
    expect(reactionToDiskVersion({ version: 'a', dirty: true }, 'a')).toBe('none');
  });

  it('shows the deleted banner when the file is gone', () => {
    expect(reactionToDiskVersion({ version: 'a', dirty: false }, '')).toBe('deletedBanner');
  });

  it('reloads a clean file that changed', () => {
    expect(reactionToDiskVersion({ version: 'a', dirty: false }, 'b')).toBe('reload');
  });

  it('shows the changed banner for a dirty file that changed', () => {
    expect(reactionToDiskVersion({ version: 'a', dirty: true }, 'b')).toBe('changedBanner');
  });

  it('stays quiet about a file already known as deleted', () => {
    expect(reactionToDiskVersion({ version: '', dirty: true }, '')).toBe('none');
  });
});
