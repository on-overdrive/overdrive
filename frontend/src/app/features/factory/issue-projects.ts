import { computed, inject, Injectable, signal } from '@angular/core';
import { FactoryStore } from './factory-store';
import { NewTasks } from './new-tasks';

const PROJECT_STORAGE_KEY = 'overdrive.factory-issue-project.';

/** The project the issues of each workflow are worked on in, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class IssueProjects {
  private readonly factory = inject(FactoryStore);
  private readonly newTasks = inject(NewTasks);
  /** Those chosen since the window opened, by workflow. */
  private readonly choices = signal<Record<string, string>>({});

  /** The only project, else the last one chosen; undefined until the user chooses. */
  readonly chosen = computed(() => {
    const projects = this.newTasks.projects();
    const workflowId = this.factory.workflow()?.id ?? '';
    const projectId = this.choices()[workflowId] ?? readProject(workflowId);
    return projects.length === 1
      ? projects[0]
      : projects.find((project) => project.id === projectId);
  });

  choose(projectId: string): void {
    const workflowId = this.factory.workflow()?.id ?? '';
    this.choices.update((choices) => ({ ...choices, [workflowId]: projectId }));
    try {
      localStorage.setItem(PROJECT_STORAGE_KEY + workflowId, projectId);
    } catch {
      // The choice applies to this session only.
    }
  }
}

function readProject(workflowId: string): string {
  try {
    return localStorage.getItem(PROJECT_STORAGE_KEY + workflowId) ?? '';
  } catch {
    return '';
  }
}
