import { Component, computed, inject, linkedSignal } from '@angular/core';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AssistantPanel } from '@features/settings/assistant-panel';
import { DialogFrame } from '@shared/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { hookSources } from './worktree-hook-setup';
import { WorktreeHookSetupStore } from './worktree-hook-setup-store';

/**
 * The offer, after a project is added, to prepare its worktrees: the default
 * agent writes the hook, or the hook of another project is copied.
 */
@Component({
  selector: 'app-worktree-hook-setup-dialog',
  imports: [TranslatePipe, DialogFrame, AssistantPanel, SelectMenu],
  template: `
    @if (store.project(); as project) {
      <app-dialog-frame
        [title]="'Prepare the worktrees of {project}' | t: { project: project.name }"
        [width]="620"
        (closed)="store.close()"
      >
        <p class="hint">
          {{
            'A hook runs in each new worktree before the agent starts: it copies the files git does not track, such as .env, and installs the dependencies.'
              | t
          }}
        </p>
        @if (store.hooks()?.global?.trim()) {
          <p class="hint">{{ 'The hook of all projects runs first.' | t }}</p>
        }
        <app-assistant-panel
          kind="worktreeHook"
          [projectId]="project.id"
          (accepted)="store.save($event)"
        />
        @if (sources().length > 0) {
          <div class="copy">
            <app-select-menu
              [label]="'Copy the hook of' | t"
              [options]="sourceOptions()"
              [value]="sourceId()"
              (valueChange)="sourceId.set($event)"
            />
            <button type="button" class="button" [disabled]="!sourceId()" (click)="copy()">
              {{ 'Copy' | t }}
            </button>
          </div>
        }
        <ng-container dialog-footer>
          <button type="button" class="link" (click)="never()">
            {{ 'Do not offer it again' | t }}
          </button>
          <span class="spacer"></span>
          <button type="button" class="button" (click)="store.close()">{{ 'Later' | t }}</button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    .hint {
      margin: 0 0 var(--space-4);
      color: var(--color-text-subtle);
    }
    .copy {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      margin-top: var(--space-5);
    }
    .spacer {
      flex: 1;
    }
    .link {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-subtle);
      cursor: pointer;
    }
    .link:hover {
      color: var(--color-text-strong);
      text-decoration: underline;
    }
  `,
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
