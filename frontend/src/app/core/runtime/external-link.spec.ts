import { describe, expect, it } from 'vitest';
import { isOpenableUrl } from './external-link';

describe('isOpenableUrl', () => {
  it('opens web pages and emails', () => {
    expect(isOpenableUrl('https://example.com/page')).toBe(true);
    expect(isOpenableUrl('HTTP://example.com')).toBe(true);
    expect(isOpenableUrl('mailto:someone@example.com')).toBe(true);
  });

  it('refuses the schemes other applications claim', () => {
    for (const url of [
      'file:///etc/passwd',
      'javascript:alert(1)',
      'vscode://extension/install',
      'smb://server/share',
      'ms-msdt:/id',
      'x-apple.systempreferences:',
      'not a url',
      '',
    ]) {
      expect(isOpenableUrl(url)).toBe(false);
    }
  });
});
