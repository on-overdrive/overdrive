import { describe, expect, it } from 'vitest';
import { DiffLineKind, type Hunk } from '@backend/domain';
import type { ColoredText } from '../code-highlighting';
import { colorHunks } from './diff-highlighting';

const { DiffLineKindAddition, DiffLineKindContext, DiffLineKindDeletion } = DiffLineKind;

function hunk(...lines: [DiffLineKind, string][]): Hunk {
  return {
    header: '@@',
    lines: lines.map(([kind, content]) => ({ kind, content, oldNumber: 1, newNumber: 1 })),
  } as Hunk;
}

const textOf = (line: ColoredText[]) => line.map(({ text }) => text).join('');
const classesOf = (line: ColoredText[], text: string) =>
  line.find((part) => part.text === text)?.classes;

describe('colorHunks', () => {
  it('colours the lines without changing their text', async () => {
    const java = hunk(
      [DiffLineKindAddition, 'public class Counter {'],
      [DiffLineKindAddition, ''],
      [DiffLineKindAddition, '    private String code = "CPT1";'],
      [DiffLineKindAddition, '}'],
    );
    const [lines] = await colorHunks('src/Counter.java', [java]);

    expect(lines.map(textOf)).toEqual(java.lines!.map(({ content }) => content));
    expect(classesOf(lines[0], 'class')).toBeTruthy();
    expect(classesOf(lines[2], '"CPT1"')).toBeTruthy();
    expect(classesOf(lines[2], '"CPT1"')).not.toBe(classesOf(lines[0], 'class'));
  });

  it('reads the two sides apart, and a comment over several lines', async () => {
    const [lines] = await colorHunks('a.ts', [
      hunk(
        [DiffLineKindDeletion, '/* opened before'],
        [DiffLineKindAddition, '/* opened'],
        [DiffLineKindContext, 'const inside = 1; */'],
        [DiffLineKindDeletion, 'const before = 1;'],
        [DiffLineKindAddition, 'const after = 1;'],
      ),
    ]);
    expect(lines[2]).toHaveLength(1);
    expect(lines[2][0].classes).toBe(lines[0][0].classes);
    expect(classesOf(lines[3], 'const')).toBeTruthy();
    expect(classesOf(lines[4], 'const')).toBe(classesOf(lines[3], 'const'));
  });

  it('colours the languages read line by line too', async () => {
    const [lines] = await colorHunks('run.sh', [
      hunk([DiffLineKindAddition, 'if true; then echo "a"; fi']),
    ]);
    expect(classesOf(lines[0], '"a"')).toBeTruthy();
  });

  it('leaves an unknown kind of file and a very large diff plain', async () => {
    const line: [DiffLineKind, string] = [DiffLineKindAddition, 'const a = 1;'];
    expect(await colorHunks('notes.unknown', [hunk(line)])).toEqual([]);
    expect(await colorHunks('a.ts', [hunk([DiffLineKindAddition, 'a'.repeat(300_001)])])).toEqual(
      [],
    );
  });
});
