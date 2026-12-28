import { computed, Injectable, signal } from '@angular/core';
import type { Project, ProjectEvent, ProjectGroup } from '@backend/domain';
import { Service as ProjectsService } from '@backend/features/projects';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { placeInSidebar, type DropZone } from './sidebar-placement';

/** The registered repositories. */
@Injectable({ providedIn: 'root' })
export class ProjectsStore {
  readonly projects = signal<Project[]>([]);
  readonly groups = signal<ProjectGroup[]>([]);
  /** Projects shown in the sidebar, pinned ones first. */
  readonly visible = computed(() => this.projects().filter((project) => !project.hidden));
  readonly hidden = computed(() => this.projects().filter((project) => project.hidden));
  /** The project or group being dragged to a new place. */
  readonly dragging = signal<string | undefined>(undefined);

  constructor() {
    void this.refresh();
    // Projects are also added from the command line.
    onRuntimeEvent<ProjectEvent>('project:added', () => void this.refresh());
    // A plain folder became a git repository: listing the projects records it.
    onRuntimeEvent<ProjectEvent>('project:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      const [projects, groups] = await Promise.all([
        ProjectsService.List(),
        ProjectsService.Groups(),
      ]);
      this.projects.set(projects ?? []);
      this.groups.set(groups ?? []);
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

  /** Chooses the Claude account the new agents of a project use; empty for the default one. */
  async setClaudeAccount(projectId: string, account: string): Promise<void> {
    await ProjectsService.SetClaudeAccount(projectId, account);
    await this.refresh();
  }

  async setHidden(projectId: string, hidden: boolean): Promise<void> {
    await ProjectsService.SetHidden(projectId, hidden);
    await this.refresh();
  }

  /** Drops a project or a group on another entry, changing the group of a project when needed. */
  async place(dragged: string, target: string, zone: DropZone): Promise<void> {
    const { order, groupOf } = placeInSidebar(
      this.groups(),
      this.projects(),
      dragged,
      target,
      zone,
    );
    if (groupOf) {
      await ProjectsService.SetGroup(groupOf.projectId, groupOf.groupId);
      this.projects.update((projects) =>
        projects.map((project) =>
          project.id === groupOf.projectId ? { ...project, groupId: groupOf.groupId } : project,
        ),
      );
    }
    await this.reorder(order);
  }

  /** Reorders projects and groups, which share one order. */
  async reorder(identifiers: string[]): Promise<void> {
    const position = (identifier: string) => identifiers.indexOf(identifier);
    const place = <T extends Project | ProjectGroup>(entry: T): T =>
      position(entry.id) >= 0 ? { ...entry, position: position(entry.id) } : entry;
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

  async remove(projectId: string): Promise<void> {
    await ProjectsService.Remove(projectId);
    await this.refresh();
  }
}
