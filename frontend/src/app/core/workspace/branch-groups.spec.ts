import { describe, expect, it } from 'vitest';
import type { Project, Task } from '@backend/domain';
import { groupByBranch } from './branch-groups';

const project = (id: string, baseBranch = 'main') =>
  ({ id, name: id, baseBranch }) as unknown as Project;
const task = (id: string, projectId: string, branch: string, updatedAt = '2026-11-27T10:00:00Z') =>
  ({ id, projectId, branch, updatedAt }) as unknown as Task;

describe('groupByBranch', () => {
  const projects = [project('api'), project('lib-core'), project('lib-utils', 'develop')];

  it('groups the workspaces of a branch across projects', () => {
    const groups = groupByBranch(
      [
        task('1', 'api', 'feature/WEB-42'),
        task('2', 'lib-core', 'feature/WEB-42'),
        task('3', 'lib-utils', 'feature/WEB-42'),
        task('4', 'api', 'fix-login', '2026-11-27T12:00:00Z'),
      ],
      projects,
    );
    expect(groups.map((group) => [group.branch, group.projectCount])).toEqual([
      ['feature/WEB-42', 3],
      ['fix-login', 1],
    ]);
    expect(groups[0].members.map((member) => member.project.id)).toEqual([
      'api',
      'lib-core',
      'lib-utils',
    ]);
  });

  it('puts the lead of a change first', () => {
    const member = { ...task('1', 'api', 'feature/WEB-42'), leadTaskId: '2' };
    const [group] = groupByBranch([member, task('2', 'lib-core', 'feature/WEB-42')], projects);
    expect(group.members.map((each) => [each.task.id, each.leads])).toEqual([
      ['2', true],
      ['1', false],
    ]);
  });

  it('leaves out long-lived branches and the base branch of each project', () => {
    const groups = groupByBranch(
      [
        task('1', 'api', 'main'),
        task('2', 'lib-core', 'master'),
        task('3', 'lib-utils', 'develop'),
        task('4', 'api', ''),
      ],
      projects,
    );
    expect(groups).toEqual([]);
  });
});
