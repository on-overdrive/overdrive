import type { Project, Task } from '@backend/domain';
import type { ProjectGroup } from '@backend/domain/models';
import { filterProjects, filtering, type ProjectFilter } from './project-filter';

/** A line of the sidebar: a group with its members, or a project outside any group. */
export type SidebarEntry =
  | { kind: 'group'; group: ProjectGroup; projects: Project[] }
  | { kind: 'project'; project: Project };

/** Rank of a group without member, after every ranked project. */
const UNRANKED = Number.MAX_SAFE_INTEGER;

/** The groups and projects the sidebar lists, in their order; `projects` are the visible ones. */
export function sidebarEntries(
  groups: ProjectGroup[],
  projects: Project[],
  tasks: Task[],
  filter: ProjectFilter,
): SidebarEntry[] {
  const groupIds = new Set(groups.map((group) => group.id));
  const ungrouped = projects.filter((project) => !groupIds.has(project.groupId));
  const entries: SidebarEntry[] = filterProjects(ungrouped, tasks, filter).map((project) => ({
    kind: 'project',
    project,
  }));
  for (const group of groups) {
    const members = projects.filter((project) => project.groupId === group.id);
    const listed = membersListed(group, members, tasks, filter);
    if (listed.length > 0 || !filtering(filter)) {
      entries.push({ kind: 'group', group, projects: listed });
    }
  }
  const rankOf = rankings(projects, tasks, filter);
  const compare = comparator(filter, rankOf);
  return entries.sort(
    (first, second) => Number(pinned(second)) - Number(pinned(first)) || compare(first, second),
  );
}

/** A group whose name matches the text lists all its members. */
function membersListed(
  group: ProjectGroup,
  members: Project[],
  tasks: Task[],
  filter: ProjectFilter,
): Project[] {
  const text = filter.text.trim().toLocaleLowerCase();
  const nameMatches = text !== '' && group.name.toLocaleLowerCase().includes(text);
  return filterProjects(members, tasks, nameMatches ? { ...filter, text: '' } : filter);
}

/** The place of each project in the order of the filter, pinned ones not first. */
function rankings(projects: Project[], tasks: Task[], filter: ProjectFilter): Map<string, number> {
  const unpinned = projects.map((project) => ({ ...project, pinned: false }));
  const ordered = filterProjects(unpinned, tasks, { ...filter, text: '', show: 'all' });
  return new Map(ordered.map((project, index) => [project.id, index]));
}

function comparator(
  filter: ProjectFilter,
  rankOf: Map<string, number>,
): (first: SidebarEntry, second: SidebarEntry) => number {
  const rank = (entry: SidebarEntry) =>
    entry.kind === 'project'
      ? (rankOf.get(entry.project.id) ?? UNRANKED)
      : Math.min(UNRANKED, ...entry.projects.map((member) => rankOf.get(member.id) ?? UNRANKED));
  switch (filter.sort) {
    case 'name':
      return (first, second) =>
        name(first).localeCompare(name(second), undefined, { sensitivity: 'base' });
    case 'custom':
      return (first, second) => position(first) - position(second);
    default:
      return (first, second) => rank(first) - rank(second);
  }
}

function pinned(entry: SidebarEntry): boolean {
  return entry.kind === 'group' ? entry.group.pinned : entry.project.pinned;
}

function name(entry: SidebarEntry): string {
  return entry.kind === 'group' ? entry.group.name : entry.project.name;
}

function position(entry: SidebarEntry): number {
  return entry.kind === 'group' ? entry.group.position : entry.project.position;
}
