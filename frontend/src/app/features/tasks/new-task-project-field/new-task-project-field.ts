import { Component, computed, inject, model } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AUTOMATIC_PROJECT } from '@core/workspace/selection-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu } from '@shared/select-menu/select-menu';

/** The project of a new task: chosen by the agent, unless the user does. */
@Component({
  selector: 'app-new-task-project-field',
  imports: [SelectMenu, TranslatePipe],
  host: { class: 'field' },
  templateUrl: './new-task-project-field.html',
})
export class NewTaskProjectField {
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);
  readonly projectId = model.required<string>();

  protected readonly automatic = computed(() => this.projectId() === AUTOMATIC_PROJECT);
  protected readonly options = computed(() => [
    { value: AUTOMATIC_PROJECT, label: this.i18n.t('Auto') },
    ...this.projects.visible().map((project) => ({ value: project.id, label: project.name })),
  ]);
}
