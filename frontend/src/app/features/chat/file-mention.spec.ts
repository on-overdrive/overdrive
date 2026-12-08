import { describe, expect, it } from 'vitest';
import { fileMention } from './file-mention';

describe('fileMention', () => {
  it('mentions a file of the worktree by its relative path', () => {
    expect(fileMention('/work/tree/src/app.ts', '/work/tree/')).toBe('@src/app.ts');
    expect(fileMention('C:\\work\\tree\\src\\app.ts', 'C:\\work\\tree')).toBe('@src/app.ts');
  });

  it('keeps other files absolute and quotes spaces', () => {
    expect(fileMention('/elsewhere/notes.md', '/work/tree')).toBe('@/elsewhere/notes.md');
    expect(fileMention('/work/tree/my notes.md', '/work/tree')).toBe('@"my notes.md"');
    expect(fileMention('/work/treehouse/a.md', '/work/tree')).toBe('@/work/treehouse/a.md');
  });
});
