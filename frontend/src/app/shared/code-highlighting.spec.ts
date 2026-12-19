import { describe, expect, it } from 'vitest';
import { colorCode } from './code-highlighting';

describe('colorCode', () => {
  it.each([
    ['bash', 'if true; then\n\n  echo "a"\nfi\n'],
    ['console', '$ echo "a"'],
    ['ts', 'const a = "a";'],
    ['py', 'a = "a"'],
    ['', '! git commit -m "a"'],
  ])('colours %s without changing its text', async (language, text) => {
    const parts = await colorCode(language, text);
    expect(parts.map((part) => part.text).join('')).toBe(text);
    expect(parts.find((part) => part.text === '"a"')?.classes).toBeTruthy();
  });

  it.each([
    ['', 'a plain "text"'],
    ['text', 'a plain "text"'],
    ['ts', 'a'.repeat(50_001)],
  ])('leaves a block plain without a known language or too long', async (language, text) => {
    expect(await colorCode(language, text)).toEqual([]);
  });
});
