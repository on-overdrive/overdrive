import { describe, expect, it } from 'vitest';

/** The most lines a template or styles may keep inline in the TypeScript. */
const MAX_INLINE_LINES = 10;

interface ComponentSource {
  path: string;
  text: string;
}

/** The files of the application that declare a component, read as text. */
async function componentSources(): Promise<ComponentSource[]> {
  const { readFileSync, readdirSync } = await import('node:fs' as string);
  const folder = 'src/app';
  return (readdirSync(folder, { recursive: true }) as string[])
    .map((file) => file.replaceAll('\\', '/'))
    .filter((file) => file.endsWith('.ts') && !file.endsWith('.spec.ts'))
    .map((file) => ({ path: file, text: readFileSync(`${folder}/${file}`, 'utf8') as string }))
    .filter((source) => source.text.includes('@Component('));
}

function inlineLines(text: string, pattern: RegExp): number {
  const match = text.match(pattern);
  return match ? match[1].trim().split('\n').length : 0;
}

describe('the components', () => {
  it(`keep at most ${MAX_INLINE_LINES} lines of template or styles inline`, async () => {
    const inline = (await componentSources()).filter(
      ({ text }) =>
        inlineLines(text, /template:\s*`([\s\S]*?)`/) > MAX_INLINE_LINES ||
        inlineLines(text, /styles:\s*\[?\s*`([\s\S]*?)`/) > MAX_INLINE_LINES,
    );
    expect(inline.map((source) => source.path)).toEqual([]);
  });

  it('with a template or styles of their own each live in a folder named after them', async () => {
    const misplaced = (await componentSources()).filter(({ path, text }) => {
      if (!/templateUrl|styleUrl/.test(text)) {
        return false;
      }
      const parts = path.split('/');
      return parts.at(-2) !== parts.at(-1)!.replace(/\.ts$/, '');
    });
    expect(misplaced.map((source) => source.path)).toEqual([]);
  });
});
