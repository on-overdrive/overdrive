import { inject, Injectable } from '@angular/core';
import type { Project } from '@backend/domain';
import { Service as ProjectChoiceService } from '@backend/features/projectchoice';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** Has the default agent choose the project a task is for. */
@Injectable({ providedIn: 'root' })
export class ProjectChooser {
  private readonly agents = inject(AgentsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  /** Fails when the agent cannot tell. The user learns of the choice, to correct it. */
  async choose(work: string): Promise<Project> {
    const provider = this.agents.defaultProvider();
    const projectId = await ProjectChoiceService.Choose({
      work,
      projectIds: this.projects.visible().map((project) => project.id),
      providerIdentifier: provider,
    });
    const project = this.projects.find(projectId);
    if (!project) {
      throw new Error(this.i18n.t('The project chosen is not there anymore'));
    }
    this.toasts.show(
      this.i18n.t('{agent} chose the project {project}', {
        agent: this.agents.displayName(provider),
        project: project.name,
      }),
    );
    return project;
  }
}
