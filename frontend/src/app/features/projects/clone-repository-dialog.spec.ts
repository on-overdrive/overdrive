import { describe, expect, it } from 'vitest';
import { repositoryNameOf } from './clone-repository-dialog';

describe('repositoryNameOf', () => {
  it('names the folder after the repository like the backend', () => {
    expect(repositoryNameOf('git@github.com:owner/tool.git')).toBe('tool');
    expect(repositoryNameOf('https://github.com/owner/tool/')).toBe('tool');
  });
});
