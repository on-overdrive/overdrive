import { describe, expect, it } from 'vitest';
import type { Project } from '@backend/domain';
import type { WorktreeHooks } from '@backend/features/tasks';
import { hookSources, needsHook } from './worktree-hook-setup';

function hooks(overrides: Partial<WorktreeHooks> = {}): WorktreeHooks {
  return {
    global: '',
    projects: {},
    globalInterpreter: '',
    projectInterpreters: {},
    repositoryScripts: {},
    ...overrides,
  };
}

const project = (id: string) => ({ id, name: id }) as Project;

describe('needsHook', () => {
  it('offers a hook to a project without one', () => {
    expect(needsHook(hooks(), 'new')).toBe(true);
    expect(needsHook(hooks({ projects: { new: '  ' } }), 'new')).toBe(true);
  });

  it('leaves alone a project with its own hook or a script in its repository', () => {
    expect(needsHook(hooks({ projects: { new: 'npm ci' } }), 'new')).toBe(false);
    expect(needsHook(hooks({ repositoryScripts: { new: 'make setup' } }), 'new')).toBe(false);
  });
});

describe('hookSources', () => {
  it('lists the other projects with a hook of their own', () => {
    const sources = hookSources(
      hooks({ projects: { api: 'npm ci', web: '', new: 'x' } }),
      [project('api'), project('web'), project('new')],
      'new',
    );
    expect(sources.map((source) => source.id)).toEqual(['api']);
  });
});
