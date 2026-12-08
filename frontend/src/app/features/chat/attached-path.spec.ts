import { describe, expect, it } from 'vitest';
import { attachedPath } from './attached-path';

describe('attachedPath', () => {
  it('escapes the special characters of a path on macOS and Linux', () => {
    expect(attachedPath('/tmp/overdrive/shot.png', false)).toBe('/tmp/overdrive/shot.png');
    expect(attachedPath('/tmp/my shot (1).png', false)).toBe('/tmp/my\\ shot\\ \\(1\\).png');
  });

  it('quotes a path with spaces on Windows', () => {
    expect(attachedPath('C:\\Temp\\shot.png', true)).toBe('C:\\Temp\\shot.png');
    expect(attachedPath('C:\\My Temp\\shot.png', true)).toBe('"C:\\My Temp\\shot.png"');
  });
});
