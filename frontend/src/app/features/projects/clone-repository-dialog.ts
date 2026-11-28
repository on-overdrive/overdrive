import { Component, computed, inject, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { DialogFrame } from '@shared/dialog-frame';
import { WorkspaceActions } from './workspace-actions';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const PARENT_FOLDER_STORAGE_KEY = 'overdrive.clone-folder';

/** Clones a repository into a folder and adds it as a project. */
@Component({
  selector: 'app-clone-repository-dialog',
  imports: [TranslatePipe, DialogFrame, Autofocus],
  template: `
    <app-dialog-frame title="Clone a repository" [width]="520" (closed)="close()">
      <form id="clone-repository" (submit)="$event.preventDefault(); clone()">
        <label class="field">
          <span class="field-label">{{ 'Repository address' | t }}</span>
          <input
            class="text-input monospace"
            autofocus
            placeholder="git@github.com:owner/repository.git"
            [value]="url()"
            (input)="url.set($any($event.target).value)"
          />
        </label>
        <div class="field">
          <span class="field-label">{{ 'Clone into' | t }}</span>
          <div class="folder">
            <span class="monospace path">{{ parentFolder() || 'Choose a folder' }}</span>
            <button type="button" class="button small" (click)="chooseFolder()">
              {{ 'Choose…' | t }}
            </button>
          </div>
          @if (destination()) {
            <span class="field-hint"
              >{{ 'Creates' | t }} <span class="monospace">{{ destination() }}</span></span
            >
          }
        </div>
      </form>
      <ng-container dialog-footer>
        <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
        <button
          type="submit"
          form="clone-repository"
          class="button primary"
          [disabled]="!canClone()"
        >
          {{ (cloning() ? 'Cloning…' : 'Clone') | t }}
        </button>
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    form {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
    }
    .folder {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .path {
      flex: 1;
      overflow: hidden;
      color: var(--color-text-muted);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class CloneRepositoryDialog {
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly toasts = inject(ToastStore);

  protected readonly url = signal('');
  protected readonly parentFolder = signal(readParentFolder());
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
      storeParentFolder(this.parentFolder());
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

function readParentFolder(): string {
  try {
    return localStorage.getItem(PARENT_FOLDER_STORAGE_KEY) ?? '';
  } catch {
    return '';
  }
}

function storeParentFolder(folder: string): void {
  try {
    localStorage.setItem(PARENT_FOLDER_STORAGE_KEY, folder);
  } catch {
    // The folder is asked again next time.
  }
}
