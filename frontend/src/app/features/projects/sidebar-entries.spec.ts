import { describe, expect, it } from 'vitest';
import type { Project } from '@backend/domain';
import type { ProjectGroup } from '@backend/domain/models';
import { DEFAULT_PROJECT_FILTER, filterProjects, type ProjectFilter } from './project-filter';
import { sidebarEntries, type SidebarEntry } from './sidebar-entries';

function project(
  id: string,
  name: string,
  position: number,
  options: { pinned?: boolean; groupId?: string } = {},
): Project {
  return {
    id,
    name,
    path: `/code/${id}`,
    baseBranch: 'main',
    gitRepository: true,
    position,
    pinned: options.pinned ?? false,
    hidden: false,
    groupId: options.groupId ?? '',
    avatarColor: '',
    avatarLetter: '',
    createdAt: '2026-01-01T00:00:00Z',
  };
}

function group(id: string, name: string, position: number, pinned = false): ProjectGroup {
  return { id, name, color: '', position, pinned, createdAt: '2026-01-01T00:00:00Z' };
}

function describeEntries(entries: SidebarEntry[]): string[] {
  return entries.map((entry) =>
    entry.kind === 'group'
      ? `${entry.group.id}[${entry.projects.map((member) => member.id).join(',')}]`
      : entry.project.id,
  );
}

function entriesOf(
  groups: ProjectGroup[],
  projects: Project[],
  filter: Partial<ProjectFilter> = {},
): string[] {
  return describeEntries(
    sidebarEntries(groups, projects, [], { ...DEFAULT_PROJECT_FILTER, ...filter }),
  );
}

describe('sidebarEntries', () => {
  it('lists ungrouped projects as filterProjects does', () => {
    const projects = [
      project('b', 'b', 1),
      project('a', 'a', 0),
      project('c', 'c', 2, { pinned: true }),
    ];

    const expected = filterProjects(projects, [], DEFAULT_PROJECT_FILTER).map((one) => one.id);

    expect(entriesOf([], projects)).toEqual(expected);
  });

  it('places a group among projects by position and orders its members', () => {
    const projects = [
      project('first', 'first', 0),
      project('last', 'last', 2),
      project('inside-two', 'inside-two', 4, { groupId: 'g' }),
      project('inside-one', 'inside-one', 3, { groupId: 'g' }),
    ];

    expect(entriesOf([group('g', 'Group', 1)], projects)).toEqual([
      'first',
      'g[inside-one,inside-two]',
      'last',
    ]);
  });

  it('puts pinned groups and projects first, and pinned members first in a group', () => {
    const projects = [
      project('plain', 'plain', 0),
      project('pinned', 'pinned', 3, { pinned: true }),
      project('member', 'member', 6, { groupId: 'g' }),
      project('pinned-member', 'pinned-member', 7, { groupId: 'g', pinned: true }),
    ];

    expect(entriesOf([group('g', 'Group', 5, true)], projects)).toEqual([
      'pinned',
      'g[pinned-member,member]',
      'plain',
    ]);
  });

  it('lists every member when the text matches the group name', () => {
    const projects = [
      project('invoices-api', 'invoices-api', 0, { groupId: 'g' }),
      project('ledger', 'ledger', 1, { groupId: 'g' }),
    ];

    expect(entriesOf([group('g', 'Billing', 0)], projects, { text: 'bill' })).toEqual([
      'g[invoices-api,ledger]',
    ]);
  });

  it('lists the group with the members matching the text only', () => {
    const projects = [
      project('invoices-api', 'invoices-api', 0, { groupId: 'g' }),
      project('ledger', 'ledger', 1, { groupId: 'g' }),
    ];

    expect(entriesOf([group('g', 'Billing', 0)], projects, { text: 'invoices' })).toEqual([
      'g[invoices-api]',
    ]);
  });

  it('drops a group whose members match nothing', () => {
    const projects = [project('ledger', 'ledger', 0, { groupId: 'g' })];

    expect(entriesOf([group('g', 'Billing', 0)], projects, { text: 'zzz' })).toEqual([]);
  });

  it('keeps an empty group by default and drops it when a filter is active', () => {
    const hiddenMember = { ...project('gone', 'gone', 0, { groupId: 'g' }), hidden: true };
    const groups = [group('g', 'Empty', 0), group('h', 'Other', 1)];
    const visible = [hiddenMember].filter((one) => !one.hidden);

    expect(entriesOf(groups, visible)).toEqual(['g[]', 'h[]']);
    expect(entriesOf(groups, visible, { show: 'pinned' })).toEqual([]);
  });

  it('sorts groups by name among the names of ungrouped projects', () => {
    const projects = [project('zeta', 'zeta', 0), project('alpha', 'alpha', 1)];

    expect(entriesOf([group('g', 'middle', 2)], projects, { sort: 'name' })).toEqual([
      'alpha',
      'g[]',
      'zeta',
    ]);
  });

  it('ranks a group at its best member for the recent sort', () => {
    const projects = [
      { ...project('old', 'old', 0), createdAt: '2026-01-01T00:00:00Z' },
      { ...project('fresh', 'fresh', 1, { groupId: 'g' }), createdAt: '2026-06-01T00:00:00Z' },
      { ...project('middle', 'middle', 2), createdAt: '2026-03-01T00:00:00Z' },
    ];

    expect(entriesOf([group('g', 'Group', 9)], projects, { sort: 'recent' })).toEqual([
      'g[fresh]',
      'middle',
      'old',
    ]);
  });
});
