import { describe, expect, it } from 'vitest';
import type { Project, ProjectGroup } from '@backend/domain';
import { placeInSidebar } from './sidebar-placement';

const project = (id: string, position: number, groupId = ''): Project =>
  ({ id, position, groupId }) as Project;
const group = (id: string, position: number): ProjectGroup => ({ id, position }) as ProjectGroup;

describe('placeInSidebar', () => {
  const groups = [group('g1', 1), group('g2', 4)];
  const projects = [
    project('a', 0),
    project('m1', 2, 'g1'),
    project('m2', 3, 'g1'),
    project('n1', 5, 'g2'),
    project('b', 6),
  ];

  it('moves an ungrouped project after another without changing group', () => {
    expect(placeInSidebar(groups, projects, 'a', 'b', 'after')).toEqual({
      order: ['g1', 'm1', 'm2', 'g2', 'n1', 'b', 'a'],
    });
  });

  it('puts an ungrouped project last in the group it is dropped into', () => {
    expect(placeInSidebar(groups, projects, 'a', 'g1', 'into')).toEqual({
      order: ['g1', 'm1', 'm2', 'a', 'g2', 'n1', 'b'],
      groupOf: { projectId: 'a', groupId: 'g1' },
    });
  });

  it('takes a member out when it is dropped before an ungrouped project', () => {
    expect(placeInSidebar(groups, projects, 'm1', 'b', 'before')).toEqual({
      order: ['a', 'g1', 'm2', 'g2', 'n1', 'm1', 'b'],
      groupOf: { projectId: 'm1', groupId: '' },
    });
  });

  it('moves a project into the group of the member it is dropped after', () => {
    expect(placeInSidebar(groups, projects, 'a', 'n1', 'after')).toEqual({
      order: ['g1', 'm1', 'm2', 'g2', 'n1', 'a', 'b'],
      groupOf: { projectId: 'a', groupId: 'g2' },
    });
  });

  it('moves a group with its members before a project', () => {
    expect(placeInSidebar(groups, projects, 'g2', 'a', 'before')).toEqual({
      order: ['g2', 'n1', 'a', 'g1', 'm1', 'm2', 'b'],
    });
  });

  it('puts a new group where a project was, then the project inside it', () => {
    const created = [...groups, group('g3', 7)];
    const grouped = placeInSidebar(created, projects, 'g3', 'a', 'before');
    expect(grouped.order).toEqual(['g3', 'a', 'g1', 'm1', 'm2', 'g2', 'n1', 'b']);
    const positioned = [...created, ...projects].map((entry) => ({
      ...entry,
      position: grouped.order.indexOf(entry.id),
    }));
    const placed = placeInSidebar(
      positioned.filter((entry) => entry.id.startsWith('g')) as ProjectGroup[],
      positioned.filter((entry) => !entry.id.startsWith('g')) as Project[],
      'a',
      'g3',
      'into',
    );
    expect(placed.order).toEqual(['g3', 'a', 'g1', 'm1', 'm2', 'g2', 'n1', 'b']);
  });

  it('leaves the order alone for a group dropped into something or onto its member', () => {
    const plain = ['a', 'g1', 'm1', 'm2', 'g2', 'n1', 'b'];
    expect(placeInSidebar(groups, projects, 'g1', 'a', 'into').order).toEqual(plain);
    expect(placeInSidebar(groups, projects, 'g1', 'm2', 'after').order).toEqual(plain);
  });
});
