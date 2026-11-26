import { Injectable, signal } from '@angular/core';
import type { Project } from '@backend/domain';
import { Service as ProjectsService } from '@backend/features/projects';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The registered repositories. */
@Injectable({ providedIn: 'root' })
export class ProjectsStore {
  readonly projects = signal<Project[]>([]);

  constructor() {
    void this.refresh();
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

  async remove(projectId: string): Promise<void> {
    await ProjectsService.Remove(projectId);
    await this.refresh();
  }
}
