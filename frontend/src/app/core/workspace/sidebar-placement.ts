import type { Project, ProjectGroup } from '@backend/domain';

export type DropZone = 'before' | 'after' | 'into';

export interface Placement {
  /** Every group and project identifier, each group followed by its members. */
  order: string[];
  /** Set when the dragged project changes group; an empty group identifier ungroups it. */
  groupOf?: { projectId: string; groupId: string };
}

/** Where dropping `dragged` on `target` puts it; an empty `target` is the end of the list, ungrouped. */
export function placeInSidebar(
  groups: ProjectGroup[],
  projects: Project[],
  dragged: string,
  target: string,
  zone: DropZone,
): Placement {
  const groupIds = new Set(groups.map((group) => group.id));
  const byPosition = (first: { position: number }, second: { position: number }) =>
    first.position - second.position;
  const members = new Map<string, string[]>(
    groups.map((group) => [
      group.id,
      projects
        .filter((project) => project.groupId === group.id)
        .sort(byPosition)
        .map((project) => project.id),
    ]),
  );
  const parentOf = new Map<string, string>(
    [...members].flatMap(([groupId, ids]) => ids.map((id): [string, string] => [id, groupId])),
  );
  const top = [...groups, ...projects.filter((project) => !parentOf.has(project.id))]
    .sort(byPosition)
    .map((item) => item.id);
  const flatten = () => top.flatMap((id) => [id, ...(members.get(id) ?? [])]);
  const known = (id: string) => groupIds.has(id) || projects.some((project) => project.id === id);
  const insert = (container: string[], anchor: string, side: DropZone) =>
    anchor
      ? container.splice(container.indexOf(anchor) + (side === 'before' ? 0 : 1), 0, dragged)
      : container.push(dragged);
  const unchanged: Placement = { order: flatten() };
  if (dragged === target || !known(dragged) || (target && !known(target))) {
    return unchanged;
  }
  if (groupIds.has(dragged)) {
    if (zone === 'into' || parentOf.get(target) === dragged) {
      return unchanged;
    }
    top.splice(top.indexOf(dragged), 1);
    insert(top, parentOf.get(target) ?? target, zone);
    return { order: flatten() };
  }
  const oldGroup = parentOf.get(dragged) ?? '';
  const oldContainer = oldGroup ? members.get(oldGroup)! : top;
  oldContainer.splice(oldContainer.indexOf(dragged), 1);
  const newGroup = zone === 'into' && groupIds.has(target) ? target : (parentOf.get(target) ?? '');
  const newContainer = newGroup ? members.get(newGroup)! : top;
  if (newGroup === target) {
    newContainer.push(dragged);
  } else {
    insert(newContainer, target, zone);
  }
  const groupOf = newGroup === oldGroup ? undefined : { projectId: dragged, groupId: newGroup };
  return { order: flatten(), ...(groupOf && { groupOf }) };
}
