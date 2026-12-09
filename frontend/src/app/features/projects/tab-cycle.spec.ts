import { describe, expect, it } from 'vitest';
import { TaskKind, type Project, type Task, type TerminalLayout } from '@backend/domain';
import { siblingStop, tabStops } from './tab-cycle';

const project = (id: string) => ({ id }) as Project;
const task = (id: string, projectId: string, kind = TaskKind.TaskKindWorktree) =>
  ({ id, projectId, kind }) as Task;
const layout = (...tabIds: string[]) =>
  ({ tabs: tabIds.map((id) => ({ id })), activeTabId: tabIds[0] }) as unknown as TerminalLayout;

describe('tabStops', () => {
  it('follows the sidebar: projects in order, the main workspace first', () => {
    const stops = tabStops(
      [project('api'), project('web')],
      [
        task('web-fix', 'web'),
        task('api-feature', 'api'),
        task('api-main', 'api', TaskKind.TaskKindMain),
        task('no-tabs', 'api'),
      ],
      { 'web-fix': layout('w1'), 'api-feature': layout('f1', 'f2'), 'api-main': layout('m1') },
    );

    expect(stops.map((stop) => stop.tabId)).toEqual(['m1', 'f1', 'f2', 'w1']);
  });
});

describe('siblingStop', () => {
  const stops = [
    { taskId: 'a', tabId: 'a1' },
    { taskId: 'a', tabId: 'a2' },
    { taskId: 'b', tabId: 'b1' },
  ];

  it('moves to the next tab, across workspaces, and goes round', () => {
    expect(siblingStop(stops, { taskId: 'a', tabId: 'a2' }, 1)).toEqual(stops[2]);
    expect(siblingStop(stops, { taskId: 'b', tabId: 'b1' }, 1)).toEqual(stops[0]);
    expect(siblingStop(stops, { taskId: 'a', tabId: 'a1' }, -1)).toEqual(stops[2]);
  });

  it('starts from the current workspace when no tab of it is active', () => {
    expect(siblingStop(stops, { taskId: 'b', tabId: '' }, 1)).toEqual(stops[2]);
    expect(siblingStop(stops, { taskId: 'none', tabId: '' }, 1)).toEqual(stops[0]);
    expect(siblingStop([], { taskId: 'a', tabId: 'a1' }, 1)).toBeUndefined();
  });
});
