import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { readCloneFolder } from '@core/workspace/clone-folder';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PullRequestBoardStore } from './pull-request-board-store';

/**
 * Asks before opening a pull request that Overdrive cannot show yet: it
 * offers to make a worktree on its branch, or, when no project has its
 * repository, to clone it into a folder the user chooses, or to add a clone
 * they already have. Then it takes them to the new workspace.
 */
@Component({
  selector: 'app-open-pull-request-dialog',
  imports: [TranslatePipe, DialogFrame, Icon],
  template: `
    @if (pullRequest(); as pull) {
      <app-dialog-frame
        [title]="'Open #{number}' | t: { number: pull.number }"
        [width]="540"
        (closed)="close()"
      >
        <p class="subject">{{ pull.title }}</p>
        @if (project(); as project) {
          <p>
            {{
              'No worktree of {project} has the branch {branch} yet. Create one?'
                | t: { project: project.name, branch: pull.branch }
            }}
          </p>
        } @else {
          <p>
            {{
              'No project has the repository {repository}. Clone it to open the branch {branch}.'
                | t: { repository: repositoryName(), branch: pull.branch }
            }}
          </p>
          <form id="clone-pull-request" (submit)="$event.preventDefault(); confirm(pull)">
            <label class="field">
              <span class="field-label">{{ 'Repository address' | t }}</span>
              <input
                class="text-input monospace"
                [value]="url()"
                (input)="url.set($any($event.target).value)"
              />
            </label>
            <div class="field">
              <span class="field-label">{{ 'Clone into' | t }}</span>
              <div class="folder">
                <span class="monospace path">{{ parentFolder() || ('Choose a folder' | t) }}</span>
                <button type="button" class="button small" (click)="chooseParentFolder()">
                  {{ 'Choose…' | t }}
                </button>
              </div>
              @if (parentFolder()) {
                <span class="field-hint"
                  >{{ 'Creates' | t }}
                  <span class="monospace"
                    >{{ parentFolder() }}/{{ pull.repository.name }}</span
                  ></span
                >
              }
            </div>
          </form>
          <button type="button" class="link" [disabled]="working()" (click)="addExisting(pull)">
            {{ 'I already have a clone: choose its folder' | t }}
          </button>
        }
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            [disabled]="!canConfirm()"
            (click)="confirm(pull)"
          >
            <app-icon name="branch" [size]="12" />
            {{ confirmLabel() | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    p {
      margin: 0;
    }
    .subject {
      color: var(--color-text-strong);
      font-weight: 600;
    }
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
    .link {
      align-self: flex-start;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .link:hover {
      text-decoration: underline;
    }
  `,
})
export class OpenPullRequestDialog {
  private readonly store = inject(PullRequestBoardStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);

  protected readonly pullRequest = this.store.opening;
  protected readonly project = computed(() => {
    const pull = this.pullRequest();
    return pull?.projectId ? this.projects.find(pull.projectId) : undefined;
  });
  protected readonly repositoryName = computed(() => {
    const repository = this.pullRequest()?.repository;
    return repository ? `${repository.owner}/${repository.name}` : '';
  });
  protected readonly url = linkedSignal(() => {
    const pull = this.pullRequest();
    return pull ? this.store.cloneAddressOf(pull) : '';
  });
  protected readonly parentFolder = signal(readCloneFolder());
  protected readonly working = signal(false);

  protected readonly canConfirm = computed(
    () =>
      !this.working() &&
      (this.project() !== undefined || (this.url().trim() !== '' && this.parentFolder() !== '')),
  );
  protected readonly confirmLabel = computed(() => {
    if (this.project()) {
      return this.working() ? 'Creating…' : 'Create the worktree';
    }
    return this.working() ? 'Cloning…' : 'Clone and open';
  });

  protected async chooseParentFolder(): Promise<void> {
    const path = await this.chooseFolder('Clone into');
    if (path) {
      this.parentFolder.set(path);
    }
  }

  protected async confirm(pull: BoardPullRequest): Promise<void> {
    if (!this.canConfirm()) {
      return;
    }
    await this.work(() =>
      this.project()
        ? this.store.openBranch(pull)
        : this.store.cloneAndOpen(pull, this.url().trim(), this.parentFolder()),
    );
  }

  protected async addExisting(pull: BoardPullRequest): Promise<void> {
    const folder = await this.chooseFolder('Choose the clone');
    if (folder) {
      await this.work(() => this.store.addAndOpen(pull, folder));
    }
  }

  protected close(): void {
    this.store.opening.set(undefined);
  }

  private async work(action: () => Promise<void>): Promise<void> {
    this.working.set(true);
    try {
      await action();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.working.set(false);
    }
  }

  private async chooseFolder(title: string): Promise<string> {
    const path = await Dialogs.OpenFile({
      Title: title,
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: 'Choose',
    });
    return path && !Array.isArray(path) ? path : '';
  }
}
