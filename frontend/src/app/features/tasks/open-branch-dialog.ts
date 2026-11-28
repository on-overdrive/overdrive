import { Component, computed, effect, inject, signal } from '@angular/core';
import { Service as WorktreesService, type Branch } from '@backend/features/worktrees';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { Combobox, type ComboboxOption } from '@shared/combobox';
import { DialogFrame } from '@shared/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Opens an existing branch, local or remote, in a worktree of its own with a
 * shell; an agent can start there later.
 */
@Component({
  selector: 'app-open-branch-dialog',
  imports: [TranslatePipe, DialogFrame, Combobox],
  template: `
    @if (project(); as project) {
      <app-dialog-frame
        [title]="'Open a branch of {project}' | t: { project: project.name }"
        [width]="480"
        (closed)="close()"
      >
        <form id="open-branch" (submit)="$event.preventDefault(); submit()">
          <div class="field">
            <span class="field-label">{{ 'Branch' | t }}</span>
            <app-combobox
              label="Branch"
              placeholder="feature/login or origin/feature/login"
              [monospace]="true"
              [options]="branchOptions()"
              [(value)]="branch"
            />
            <span class="field-hint">
              {{
                'It opens in a new worktree with a terminal. A remote branch gets a local branch tracking it.'
                  | t
              }}
            </span>
          </div>
        </form>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button type="submit" form="open-branch" class="button primary" [disabled]="!canSubmit()">
            {{ (submitting() ? 'Opening…' : 'Open') | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
})
export class OpenBranchDialog {
  private readonly selection = inject(SelectionStore);
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);

  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForBranch() ?? ''),
  );
  protected readonly branch = signal('');
  protected readonly submitting = signal(false);
  private readonly branches = signal<Branch[]>([]);

  /** Branches already open in a workspace are left out. */
  protected readonly branchOptions = computed<ComboboxOption[]>(() => {
    const projectId = this.project()?.id;
    const open = new Set(
      this.tasks
        .tasks()
        .filter((task) => task.projectId === projectId)
        .map((task) => task.branch),
    );
    return this.branches()
      .filter((branch) => !open.has(branch.name))
      .map((branch) => ({ value: branch.name, detail: branch.remote ? 'remote' : undefined }));
  });
  protected readonly canSubmit = computed(() => this.branch().trim() !== '' && !this.submitting());

  constructor() {
    effect(() => {
      const path = this.project()?.path;
      if (inDesktopHost() && path) {
        void WorktreesService.Branches(path).then((branches) => this.branches.set(branches ?? []));
      }
    });
  }

  protected close(): void {
    this.selection.projectIdForBranch.set(undefined);
  }

  protected async submit(): Promise<void> {
    const project = this.project();
    const branch = this.branch().trim();
    if (!project || !this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    try {
      // Creating the task shows it.
      await this.tasks.create({
        projectId: project.id,
        // A remote branch is named as its local copy will be.
        title: this.isRemote(branch) ? branch.slice(branch.indexOf('/') + 1) : branch,
        providerIdentifier: this.agents.defaultProvider(),
        contextProfileIdentifier: '',
        startPoint: { kind: 'existingBranch', value: branch },
        branchName: '',
        notes: '',
        issueDescription: '',
        pinnedFiles: [],
        withoutAgent: true,
        prompt: '',
      });
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.submitting.set(false);
    }
  }

  private isRemote(name: string): boolean {
    return this.branches().some((branch) => branch.remote && branch.name === name);
  }
}
