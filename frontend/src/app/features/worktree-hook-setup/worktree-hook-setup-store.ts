import { inject, Injectable, signal } from '@angular/core';
import type { Project } from '@backend/domain';
import { Service as TasksService, type WorktreeHooks } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { needsHook } from './worktree-hook-setup';

const ENABLED_STORAGE_KEY = 'overdrive.worktreeHookOffer';

/**
 * Offers to set up the worktree hook of a project just added: written by the
 * default agent, or copied from another project.
 */
@Injectable({ providedIn: 'root' })
export class WorktreeHookSetupStore {
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  /** The project the offer is for, while it shows. */
  readonly project = signal<Project | undefined>(undefined);
  readonly hooks = signal<WorktreeHooks | undefined>(undefined);
  /** Whether projects just added are offered a hook. */
  readonly enabled = signal(readEnabled());

  /** Shows the offer for a project just added, unless it needs no hook. */
  async offer(project: Project): Promise<void> {
    if (!this.enabled() || !project.gitRepository || !inDesktopHost()) {
      return;
    }
    try {
      const hooks = await TasksService.WorktreeHooks();
      if (needsHook(hooks, project.id)) {
        this.hooks.set(hooks);
        this.project.set(project);
      }
    } catch {
      // Without the hooks, the offer is not worth an error: the settings still have them.
    }
  }

  /** Saves the hook of the project on offer, with its interpreter. */
  async save(script: string, interpreter = ''): Promise<void> {
    const project = this.project();
    if (!project) {
      return;
    }
    try {
      await TasksService.SetWorktreeHook(project.id, script);
      if (interpreter) {
        await TasksService.SetWorktreeHookInterpreter(project.id, interpreter);
      }
      this.toasts.show(
        this.i18n.t('The worktrees of {project} will be prepared by this hook', {
          project: project.name,
        }),
        'success',
      );
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  close(): void {
    this.project.set(undefined);
    this.hooks.set(undefined);
  }

  setEnabled(enabled: boolean): void {
    this.enabled.set(enabled);
    try {
      localStorage.setItem(ENABLED_STORAGE_KEY, String(enabled));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readEnabled(): boolean {
  try {
    return localStorage.getItem(ENABLED_STORAGE_KEY) !== 'false';
  } catch {
    return true;
  }
}
