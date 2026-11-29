import { Component, computed, inject, input, output, signal } from '@angular/core';
import type { WorktreeHooks } from '@backend/features/tasks';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { AssistantPanel } from './assistant-panel';

/** A hook the user accepted, for one project or, without one, all of them. */
export interface ProposedHook {
  projectId: string;
  script: string;
}

/** The assistant of the worktree hooks: it writes the one of the chosen scope. */
@Component({
  selector: 'app-worktree-hook-assistant',
  imports: [TranslatePipe, AssistantPanel, SelectMenu],
  template: `
    @for (id of [projectId()]; track id) {
      <app-assistant-panel
        kind="worktreeHook"
        [current]="current()"
        [projectId]="id"
        (accepted)="accepted.emit({ projectId: id, script: $event })"
      >
        <app-select-menu
          [label]="'Hook to write' | t"
          [options]="options()"
          [value]="projectId()"
          (valueChange)="projectId.set($event)"
        />
      </app-assistant-panel>
    }
  `,
})
export class WorktreeHookAssistant {
  readonly hooks = input.required<WorktreeHooks>();
  readonly accepted = output<ProposedHook>();

  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly projectId = signal('');
  protected readonly options = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.projects.visible().map((project) => ({ value: project.id, label: project.name })),
  ]);
  protected readonly current = computed(() =>
    this.projectId() ? (this.hooks().projects?.[this.projectId()] ?? '') : this.hooks().global,
  );
}
