import { Component, computed, inject, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { readCloneFolder, storeCloneFolder } from '@core/workspace/clone-folder';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { WorkspaceActions } from '../workspace-actions';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Clones a repository into a folder and adds it as a project. */
@Component({
  selector: 'app-clone-repository-dialog',
  imports: [TranslatePipe, DialogFrame, Autofocus],
  templateUrl: './clone-repository-dialog.html',
  styleUrl: './clone-repository-dialog.css',
})
export class CloneRepositoryDialog {
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly toasts = inject(ToastStore);

  protected readonly url = signal('');
  protected readonly parentFolder = signal(readCloneFolder());
  protected readonly cloning = signal(false);
  protected readonly destination = computed(() => {
    const name = repositoryNameOf(this.url());
    return name && this.parentFolder() ? `${this.parentFolder()}/${name}` : '';
  });
  protected readonly canClone = computed(() => this.destination() !== '' && !this.cloning());

  protected async chooseFolder(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: 'Clone into',
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: 'Choose',
    });
    if (path && !Array.isArray(path)) {
      this.parentFolder.set(path);
    }
  }

  protected async clone(): Promise<void> {
    if (!this.canClone()) {
      return;
    }
    this.cloning.set(true);
    try {
      const project = await this.projects.clone(this.url(), this.parentFolder());
      storeCloneFolder(this.parentFolder());
      this.close();
      await this.actions.welcome(project);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.cloning.set(false);
    }
  }

  protected close(): void {
    this.selection.cloneOpen.set(false);
  }
}

/** The folder name of a clone, as the backend derives it. */
export function repositoryNameOf(url: string): string {
  const trimmed = url
    .trim()
    .replace(/\/+$/, '')
    .replace(/\.git$/, '');
  return trimmed.split(/[/:]/).pop() ?? '';
}
