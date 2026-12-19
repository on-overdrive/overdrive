import { describe, expect, it } from 'vitest';
import { TaskKind, TaskStatus, type Project, type Task } from '@backend/domain';
import { DEFAULT_PROJECT_FILTER, filterProjects, type ProjectFilter } from './project-filter';

function project(id: string, name: string, position: number, pinned = false): Project {
  return {
    id,
    name,
    path: `/code/${id}`,
    baseBranch: 'main',
    gitRepository: true,
    position,
    pinned,
    hidden: false,
    groupId: '',
    avatarColor: '',
    avatarLetter: '',
    claudeAccount: '',
    createdAt: '2026-01-01T00:00:00Z',
  };
}

function task(projectId: string, kind: TaskKind, status: TaskStatus, updatedAt: string): Task {
  return {
    id: `${projectId}-${kind}-${updatedAt}`,
    projectId,
    kind,
    title: '',
    branch: '',
    worktreePath: '',
    startPoint: '',
    providerIdentifier: '',
    contextProfileIdentifier: '',
    leadTaskId: '',
    leadTerminalId: '',
    status,
    createdAt: updatedAt,
    updatedAt,
  };
}

const PROJECTS = [
  project('api', 'Billing API', 0),
  project('web', 'storefront', 1),
  project('tools', 'Admin tools', 2, true),
];
const TASKS = [
  task('api', TaskKind.TaskKindMain, TaskStatus.TaskStatusIdle, '2026-03-01T00:00:00Z'),
  task('api', TaskKind.TaskKindWorktree, TaskStatus.TaskStatusRunning, '2026-02-01T00:00:00Z'),
  task('api', TaskKind.TaskKindWorktree, TaskStatus.TaskStatusIdle, '2026-02-02T00:00:00Z'),
  task('web', TaskKind.TaskKindWorktree, TaskStatus.TaskStatusCompleted, '2026-04-01T00:00:00Z'),
];

describe('filterProjects', () => {
  const cases: { name: string; filter: Partial<ProjectFilter>; expected: string[] }[] = [
    { name: 'keeps the custom order, pinned first', filter: {}, expected: ['tools', 'api', 'web'] },
    { name: 'finds a name, case ignored', filter: { text: 'BILL' }, expected: ['api'] },
    { name: 'finds a folder', filter: { text: '/code/web' }, expected: ['web'] },
    { name: 'shows the projects at work', filter: { show: 'active' }, expected: ['api'] },
    {
      name: 'shows the projects with worktrees',
      filter: { show: 'withWorktrees' },
      expected: ['api', 'web'],
    },
    { name: 'shows the pinned projects', filter: { show: 'pinned' }, expected: ['tools'] },
    { name: 'sorts by name', filter: { sort: 'name' }, expected: ['tools', 'api', 'web'] },
    { name: 'sorts by activity', filter: { sort: 'recent' }, expected: ['tools', 'web', 'api'] },
    {
      name: 'sorts by worktrees',
      filter: { sort: 'worktrees', show: 'withWorktrees' },
      expected: ['api', 'web'],
    },
  ];
  for (const testCase of cases) {
    it(testCase.name, () => {
      const filter = { ...DEFAULT_PROJECT_FILTER, ...testCase.filter };
      expect(filterProjects(PROJECTS, TASKS, filter).map((kept) => kept.id)).toEqual(
        testCase.expected,
      );
    });
  }
});
