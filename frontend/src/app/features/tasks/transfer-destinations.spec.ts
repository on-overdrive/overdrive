import { describe, expect, it } from 'vitest';
import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import { transferDestinations } from './transfer-destinations';

const task = (id: string, changes: Partial<Task> = {}): Task => ({
  id,
  projectId: 'shop',
  kind: TaskKind.TaskKindWorktree,
  title: id,
  branch: `feature/${id}`,
  worktreePath: `/${id}`,
  startPoint: '',
  providerIdentifier: 'claude-code',
  contextProfileIdentifier: '',
  leadTaskId: '',
  leadTerminalId: '',
  status: TaskStatus.TaskStatusIdle,
  createdAt: '',
  updatedAt: '',
  ...changes,
});
const names = { current: 'This worktree', projectFolder: 'Project folder' };

describe('transferDestinations', () => {
  it('offers the current worktree first, then the project folder and the other tasks', () => {
    const tasks = [
      task('search'),
      task('cart'),
      task('main', { kind: TaskKind.TaskKindMain, branch: 'main' }),
    ];
    expect(transferDestinations(tasks, 'cart', names)).toEqual([
      { value: 'cart', label: 'This worktree · feature/cart' },
      { value: 'main', label: 'Project folder · main' },
      { value: 'search', label: 'search · feature/search' },
    ]);
  });

  it('leaves out the other projects and the worktrees that are not ready or the same', () => {
    const tasks = [
      task('cart'),
      task('elsewhere', { projectId: 'blog' }),
      task('creating', { status: TaskStatus.TaskStatusCreating }),
      task('failed', { worktreePath: '' }),
      task('same-folder', { worktreePath: '/cart' }),
    ];
    expect(transferDestinations(tasks, 'cart', names).map(({ value }) => value)).toEqual(['cart']);
  });

  it('does not repeat a branch that is also the title', () => {
    const tasks = [task('cart'), task('search', { branch: 'search' })];
    expect(transferDestinations(tasks, 'cart', names)[1].label).toBe('search');
  });
});
