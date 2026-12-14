import { computed, Injectable, signal } from '@angular/core';
import type { Project, ProjectEvent } from '@backend/domain';
import type { ProjectGroup } from '@backend/domain/models';
import { Service as ProjectsService } from '@backend/features/projects';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The registered repositories. */
@Injectable({ providedIn: 'root' })
export class ProjectsStore {
  readonly projects = signal<Project[]>([]);
  readonly groups = signal<ProjectGroup[]>([]);
  /** Projects shown in the sidebar, pinned ones first. */
  readonly visible = computed(() => this.projects().filter((project) => !project.hidden));
  readonly hidden = computed(() => this.projects().filter((project) => project.hidden));
  /** The project being dragged to a new place. */
  readonly dragging = signal<string | undefined>(undefined);

  constructor() {
    void this.refresh();
    // Projects are also added from the command line.
    onRuntimeEvent<ProjectEvent>('project:added', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.projects.set((await ProjectsService.List()) ?? []);
      this.groups.set((await ProjectsService.Groups()) ?? []);
    }
  }

  find(projectId: string): Project | undefined {
    return this.projects().find((project) => project.id === projectId);
  }

  findGroup(groupId: string): ProjectGroup | undefined {
    return this.groups().find((group) => group.id === groupId);
  }

  async add(path: string): Promise<Project> {
    const project = await ProjectsService.Add(path);
    await this.refresh();
    return project;
  }

  async clone(url: string, parentFolder: string): Promise<Project> {
    const project = await ProjectsService.Clone(url, parentFolder);
    await this.refresh();
    return project;
  }

  async setPinned(projectId: string, pinned: boolean): Promise<void> {
    await ProjectsService.SetPinned(projectId, pinned);
    await this.refresh();
  }

  async setAvatar(projectId: string, color: string, letter: string): Promise<void> {
    await ProjectsService.SetAvatar(projectId, color, letter);
    await this.refresh();
  }

  async setHidden(projectId: string, hidden: boolean): Promise<void> {
    await ProjectsService.SetHidden(projectId, hidden);
    await this.refresh();
  }

  /** Moves a project before or after another one. */
  async move(projectId: string, targetId: string, placeAfter: boolean): Promise<void> {
    const order = moveIdentifier(
      this.projects().map((project) => project.id),
      projectId,
      targetId,
      placeAfter,
    );
    this.projects.update((projects) =>
      order.map((identifier) => projects.find((project) => project.id === identifier)!),
    );
    await ProjectsService.Reorder(order);
    await this.refresh();
  }

  /** Reorders projects and groups, which share one order. */
  async reorder(identifiers: string[]): Promise<void> {
    const entries = new Map<string, Project | ProjectGroup>(
      [...this.projects(), ...this.groups()].map((entry) => [entry.id, entry]),
    );
    const position = (identifier: string) => identifiers.indexOf(identifier);
    const place = <T extends Project | ProjectGroup>(entry: T): T =>
      entries.has(entry.id) && position(entry.id) >= 0
        ? { ...entry, position: position(entry.id) }
        : entry;
    this.projects.update((projects) => projects.map(place));
    this.groups.update((groups) => groups.map(place));
    await ProjectsService.Reorder(identifiers);
    await this.refresh();
  }

  async createGroup(name: string, color: string): Promise<ProjectGroup> {
    const group = await ProjectsService.CreateGroup(name, color);
    await this.refresh();
    return group;
  }

  async updateGroup(groupId: string, name: string, color: string): Promise<void> {
    await ProjectsService.UpdateGroup(groupId, name, color);
    await this.refresh();
  }

  async setGroupPinned(groupId: string, pinned: boolean): Promise<void> {
    await ProjectsService.SetGroupPinned(groupId, pinned);
    await this.refresh();
  }

  async deleteGroup(groupId: string): Promise<void> {
    await ProjectsService.DeleteGroup(groupId);
    await this.refresh();
  }

  /** Puts a project in a group; an empty identifier takes it out. */
  async setGroup(projectId: string, groupId: string): Promise<void> {
    await ProjectsService.SetGroup(projectId, groupId);
    await this.refresh();
  }

  async remove(projectId: string): Promise<void> {
    await ProjectsService.Remove(projectId);
    await this.refresh();
  }
}

/** Returns the identifiers with one moved before or after a target. */
export function moveIdentifier(
  identifiers: string[],
  moved: string,
  target: string,
  placeAfter: boolean,
): string[] {
  if (moved === target) {
    return identifiers;
  }
  const without = identifiers.filter((identifier) => identifier !== moved);
  const targetIndex = without.indexOf(target);
  if (targetIndex < 0) {
    return identifiers;
  }
  without.splice(placeAfter ? targetIndex + 1 : targetIndex, 0, moved);
  return without;
}
