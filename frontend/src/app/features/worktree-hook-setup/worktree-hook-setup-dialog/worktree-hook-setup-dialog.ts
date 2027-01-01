import { Component, computed, inject, linkedSignal } from '@angular/core';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AssistantPanel } from '@features/settings/assistant-panel/assistant-panel';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { hookSources } from '../worktree-hook-setup';
import { WorktreeHookSetupStore } from '../worktree-hook-setup-store';

/**
 * The offer, after a project is added, to prepare its worktrees: the default
 * agent writes the hook, or the hook of another project is copied.
 */
@Component({
  selector: 'app-worktree-hook-setup-dialog',
  imports: [TranslatePipe, DialogFrame, AssistantPanel, SelectMenu],
  templateUrl: './worktree-hook-setup-dialog.html',
  styleUrl: './worktree-hook-setup-dialog.css',
})
export class WorktreeHookSetupDialog {
  protected readonly store = inject(WorktreeHookSetupStore);
  protected readonly agents = inject(AgentsStore);
  private readonly projects = inject(ProjectsStore);

  protected readonly sources = computed(() => {
    const hooks = this.store.hooks();
    const project = this.store.project();
    return hooks && project ? hookSources(hooks, this.projects.visible(), project.id) : [];
  });
  protected readonly sourceOptions = computed<SelectMenuOption<string>[]>(() =>
    this.sources().map((project) => ({ value: project.id, label: project.name })),
  );
  protected readonly sourceId = linkedSignal(() => this.sources()[0]?.id ?? '');

  protected async copy(): Promise<void> {
    const hooks = this.store.hooks();
    const sourceId = this.sourceId();
    if (!hooks || !sourceId) {
      return;
    }
    await this.store.save(
      hooks.projects?.[sourceId] ?? '',
      hooks.projectInterpreters?.[sourceId] ?? '',
    );
  }

  protected never(): void {
    this.store.setEnabled(false);
    this.store.close();
  }
}
