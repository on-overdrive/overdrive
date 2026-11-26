import { Component, computed, inject } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffFile } from '@shared/diff/diff-file';
import { EmptyState } from '@shared/empty-state';
import { IconButton } from '@shared/icon-button';
import { DiffSummary } from './diff-summary';

/** Files this collapses by default, to keep long reviews readable. */
const COLLAPSE_ABOVE_FILE_COUNT = 12;

/** Every change of the task since it left its base branch, for review. */
@Component({
  selector: 'app-diff-panel',
  imports: [DiffFile, DiffSummary, EmptyState, IconButton],
  template: `
    <header>
      <div>
        <span class="title"
          >Against <span class="monospace">{{ baseBranch() }}</span></span
        >
        <app-diff-summary [changes]="changes.againstBase()" />
      </div>
      <app-icon-button icon="refresh" label="Refresh" (pressed)="changes.refresh()" />
    </header>
    @if (changes.error()) {
      <p class="error">{{ changes.error() }}</p>
    }
    <div class="files">
      @for (change of changes.againstBase(); track change.path) {
        <app-diff-file [change]="change" [startCollapsed]="collapseAll()" />
      } @empty {
        <app-empty-state
          icon="diff"
          title="No change yet"
          description="Changes of the agent appear here as it works."
        />
      }
    </div>
  `,
  styleUrl: './diff-panel.css',
})
export class DiffPanel {
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  protected readonly baseBranch = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? (this.projects.find(task.projectId)?.baseBranch ?? '') : '';
  });
  protected readonly collapseAll = computed(
    () => this.changes.againstBase().length > COLLAPSE_ABOVE_FILE_COUNT,
  );
}
