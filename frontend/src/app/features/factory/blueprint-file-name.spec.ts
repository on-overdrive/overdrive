import { describe, expect, it } from 'vitest';
import { blueprintFileName } from './blueprint-file-name';

describe('blueprintFileName', () => {
  it.each([
    ['Bug fix', 'bug-fix.json'],
    [' Revue / Équipe ', 'revue-equipe.json'],
    ['修复', '修复.json'],
    ['../..', 'workflow.json'],
  ])('names the file of "%s" %s', (name, expected) => {
    expect(blueprintFileName(name)).toBe(expected);
  });
});
