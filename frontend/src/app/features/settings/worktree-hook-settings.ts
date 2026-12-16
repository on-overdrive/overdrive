import { Component, effect, inject, signal, untracked } from '@angular/core';
import { Service as TasksService, type WorktreeHooks } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon';
import { ProjectAvatar } from '@shared/project-avatar';
import { ScriptRepairStore } from '@features/scripts/script-repair-store';
import {
  WorktreeHookAssistant,
  type FailedHook,
  type ProposedHook,
} from './worktree-hook-assistant';
import { WorktreeHookCard } from './worktree-hook-card';
import { WorktreeHookOfferCard } from './worktree-hook-offer-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The scripts run after a worktree is created: for every project, then per project. */
@Component({
  selector: 'app-worktree-hook-settings',
  imports: [
    TranslatePipe,
    WorktreeHookAssistant,
    WorktreeHookCard,
    WorktreeHookOfferCard,
    Icon,
    ProjectAvatar,
  ],
  template: `
    <p class="muted">
      {{
        'They run in a Setup tab of the new worktree, before the agent starts, and stop at the first error.'
          | t
      }}
      <span class="monospace">$OVERDRIVE_REPOSITORY_PATH</span>,
      <span class="monospace">$OVERDRIVE_WORKTREE_PATH</span> {{ 'and' | t }}
      <span class="monospace">$OVERDRIVE_BRANCH</span> {{ 'tell them where they run.' | t }}
    </p>
    <app-worktree-hook-offer-card />
    @if (hooks(); as hooks) {
      <app-worktree-hook-assistant [hooks]="hooks" [failed]="failed()" (accepted)="apply($event)" />
      <app-worktree-hook-card
        [title]="'All projects' | t"
        [script]="hooks.global"
        [interpreter]="hooks.globalInterpreter"
        (edited)="record('', $event)"
        (interpreterChanged)="recordInterpreter('', $event)"
      >
        <app-icon hook-icon name="sparkle" [size]="18" />
      </app-worktree-hook-card>
      @for (project of projects.visible(); track project.id) {
        <app-worktree-hook-card
          [projectId]="project.id"
          [title]="project.name"
          [script]="hooks.projects?.[project.id] ?? ''"
          [repositoryScript]="hooks.repositoryScripts?.[project.id] ?? ''"
          [interpreter]="hooks.projectInterpreters?.[project.id] ?? ''"
          (edited)="record(project.id, $event)"
          (interpreterChanged)="recordInterpreter(project.id, $event)"
        >
          <app-project-avatar
            hook-icon
            [name]="project.name"
            [color]="project.avatarColor"
            [letter]="project.avatarLetter"
            [size]="20"
          />
        </app-worktree-hook-card>
      }
    }
  `,
  styleUrl: './settings-section.css',
  styles: `
    :host {
      gap: var(--space-5);
    }
  `,
})
export class WorktreeHookSettings {
  protected readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly hooks = signal<WorktreeHooks | undefined>(undefined);
  /** The hook that failed, when the user asked to fix it. */
  protected readonly failed = signal<FailedHook | undefined>(undefined);

  constructor() {
    const repairs = inject(ScriptRepairStore);
    effect(() => {
      const hooks = this.hooks();
      if (hooks && repairs.pending()) {
        untracked(() => {
          const repair = repairs.take('worktreeHook');
          if (repair) {
            this.failed.set({
              projectId: failedHook(hooks, repair.projectId),
              terminalId: repair.terminalId,
            });
          }
        });
      }
    });
    const empty: WorktreeHooks = {
      global: '',
      projects: {},
      globalInterpreter: '',
      projectInterpreters: {},
      repositoryScripts: {},
    };
    if (!inDesktopHost()) {
      this.hooks.set(empty);
      return;
    }
    void TasksService.WorktreeHooks()
      .then((hooks) => this.hooks.set(hooks))
      .catch((error) => {
        this.toasts.showFailure(error);
        this.hooks.set(empty);
      });
  }

  protected async apply({ projectId, script }: ProposedHook): Promise<void> {
    try {
      await TasksService.SetWorktreeHook(projectId, script);
      this.record(projectId, script);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected record(projectId: string, script: string): void {
    this.hooks.update(
      (hooks) =>
        hooks &&
        (projectId
          ? { ...hooks, projects: { ...hooks.projects, [projectId]: script } }
          : { ...hooks, global: script }),
    );
  }

  protected recordInterpreter(projectId: string, interpreter: string): void {
    this.hooks.update(
      (hooks) =>
        hooks &&
        (projectId
          ? {
              ...hooks,
              projectInterpreters: { ...hooks.projectInterpreters, [projectId]: interpreter },
            }
          : { ...hooks, globalInterpreter: interpreter }),
    );
  }
}

/**
 * The hook to fix for a project: its own, else the one of all projects, else
 * a new one of its own, when only the script of the repository ran.
 */
function failedHook(hooks: WorktreeHooks, projectId: string): string {
  if (hooks.projects?.[projectId]?.trim()) {
    return projectId;
  }
  return hooks.global.trim() ? '' : projectId;
}
