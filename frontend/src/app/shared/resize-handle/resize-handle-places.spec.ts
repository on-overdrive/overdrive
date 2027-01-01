import { describe, expect, it } from 'vitest';

/** The rules that place a handle: the ones of its tag or of its class. */
const PLACED = /(?:app-resize-handle|\.[\w-]*handle) \{([^}]*)\}/g;

describe('the places of the resize handles', () => {
  it('give the line they resize, in both reading directions, not a number made by hand', async () => {
    const { readdirSync, readFileSync } = await import('node:fs' as string);
    const files = (readdirSync('src/app', { recursive: true }) as string[]).filter(
      (file) => file.endsWith('.css') && !file.includes('resize-handle'),
    );
    const places: string[] = [];
    for (const file of files) {
      for (const [, rules] of (readFileSync(`src/app/${file}`, 'utf8') as string).matchAll(
        PLACED,
      )) {
        if (/^\s*(left|right|top|bottom|inset)/m.test(rules) && !rules.includes('width')) {
          places.push(`${file}: ${rules.trim()}`);
        }
      }
    }
    expect(places.length).toBeGreaterThanOrEqual(8);
    for (const place of places) {
      expect(place).not.toMatch(/\b(left|right): |\dpx/);
    }
  });
});
