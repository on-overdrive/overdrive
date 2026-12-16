import { describe, expect, it } from 'vitest';

describe('the dialogs of the workspace', () => {
  it('come after the settings, which would cover them otherwise', async () => {
    const { readFileSync } = await import('node:fs' as string);
    const shell = readFileSync(
      'src/app/features/workspace-shell/workspace-shell.html',
      'utf8',
    ) as string;
    const settings = shell.indexOf('<app-settings-dialog');
    expect(settings).toBeGreaterThan(-1);
    for (const dialog of [
      'worktree-hook-setup-dialog',
      'stale-worktrees-dialog',
      'stale-branches-dialog',
    ]) {
      expect(shell.indexOf(`<app-${dialog}`), dialog).toBeGreaterThan(settings);
    }
  });
});
