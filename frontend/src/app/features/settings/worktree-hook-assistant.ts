import { Component, computed, inject, input, linkedSignal, output } from '@angular/core';
import type { WorktreeHooks } from '@backend/features/tasks';
import { ScriptsStore } from '@core/scripts/scripts-store';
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

/** A hook that failed in the Setup terminal of a worktree, to fix. */
export interface FailedHook {
  /** The hook to fix, empty for the one of all projects. */
  projectId: string;
  terminalId: string;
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
        [interpreter]="interpreter()"
        [projectId]="id"
        [failedTerminalId]="failed()?.projectId === id ? failed()!.terminalId : ''"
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
  readonly failed = input<FailedHook | undefined>(undefined);
  readonly accepted = output<ProposedHook>();

  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);
  private readonly scripts = inject(ScriptsStore);
  protected readonly projectId = linkedSignal(() => this.failed()?.projectId ?? '');
  protected readonly options = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.projects.visible().map((project) => ({ value: project.id, label: project.name })),
  ]);
  protected readonly current = computed(() =>
    this.projectId() ? (this.hooks().projects?.[this.projectId()] ?? '') : this.hooks().global,
  );
  /** The interpreter of the hook, so the agent writes for it; empty for the default shell. */
  protected readonly interpreter = computed(() => {
    const hooks = this.hooks();
    const identifier = this.projectId()
      ? (hooks.projectInterpreters?.[this.projectId()] ?? '')
      : hooks.globalInterpreter;
    return this.scripts.interpreter(identifier)?.displayName ?? '';
  });
}
