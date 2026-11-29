import { describe, expect, it } from 'vitest';
import { droppedPathsText } from './dropped-paths';

describe('droppedPathsText', () => {
  it('escapes paths as a Unix terminal does', () => {
    expect(droppedPathsText(['/tmp/Screen Shot (1).png', '/tmp/a.png'], false)).toBe(
      '/tmp/Screen\\ Shot\\ \\(1\\).png /tmp/a.png ',
    );
  });

  it('quotes paths with spaces on Windows', () => {
    expect(droppedPathsText(['C:\\My Images\\a.png', 'C:\\a.png'], true)).toBe(
      '"C:\\My Images\\a.png" C:\\a.png ',
    );
  });
});
