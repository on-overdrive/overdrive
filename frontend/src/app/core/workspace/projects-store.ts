import { computed, Injectable, signal } from '@angular/core';
import type { Project, ProjectEvent } from '@backend/domain';
import { Service as ProjectsService } from '@backend/features/projects';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The registered repositories. */
@Injectable({ providedIn: 'root' })
export class ProjectsStore {
  readonly projects = signal<Project[]>([]);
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
    }
  }

  find(projectId: string): Project | undefined {
    return this.projects().find((project) => project.id === projectId);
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
