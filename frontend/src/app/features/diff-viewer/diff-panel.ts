import { Component, computed, inject, signal } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffFile } from '@shared/diff/diff-file';
import type { ImageLoader } from '@shared/diff/image-preview';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { DiffSummary } from './diff-summary';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Files this collapses by default, to keep long reviews readable. */
const COLLAPSE_ABOVE_FILE_COUNT = 12;
/** Files above which a filter helps find one. */
const FILTER_ABOVE_FILE_COUNT = 8;

/** Every change of the task since it left its base branch, for review. */
@Component({
  selector: 'app-diff-panel',
  imports: [TranslatePipe, DiffFile, DiffSummary, EmptyState, Icon, IconButton],
  template: `
    <header>
      <div class="heading">
        <span class="title">
          {{ 'Against' | t }} <span class="monospace">{{ baseBranch() }}</span>
        </span>
        <app-diff-summary [changes]="changes.againstBase()" />
      </div>
      <div class="actions">
        @if (changes.againstBase().length > 0) {
          <app-icon-button
            [icon]="allExpanded() ? 'chevronRight' : 'chevronDown'"
            [label]="allExpanded() ? 'Collapse all' : 'Expand all'"
            (pressed)="toggleAll()"
          />
        }
        <app-icon-button icon="refresh" label="Refresh" (pressed)="changes.refresh()" />
        @if (changes.againstBase().length > 0) {
          <button type="button" class="button" (click)="panels.openReview()">
            <app-icon name="review" [size]="14" />{{ 'Review' | t }}
          </button>
        }
      </div>
    </header>
    @if (changes.againstBase().length > filterThreshold) {
      <input
        class="text-input filter"
        type="search"
        [placeholder]="'Filter files' | t"
        [attr.aria-label]="'Filter files' | t"
        [value]="filter()"
        (input)="filter.set($any($event.target).value)"
      />
    }
    @if (changes.error()) {
      <p class="error">{{ changes.error() }}</p>
    }
    <div class="files">
      @for (change of visibleChanges(); track change.path + ':' + generation()) {
        <app-diff-file
          [change]="change"
          [startCollapsed]="!allExpanded()"
          [imageLoader]="imageLoader"
        />
      } @empty {
        @if (filter()) {
          <p class="note">No file matches “{{ filter() }}”.</p>
        } @else {
          <app-empty-state
            icon="diff"
            title="No change yet"
            description="Changes of the agent appear here as it works."
          />
        }
      }
    </div>
  `,
  styleUrl: './diff-panel.css',
})
export class DiffPanel {
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly filterThreshold = FILTER_ABOVE_FILE_COUNT;
  protected readonly filter = signal('');
  protected readonly imageLoader: ImageLoader = (change) =>
    this.changes.imageVersionsAgainstBase(change);
  /** The user's choice; until then, small reviews open and long ones stay closed. */
  private readonly expandedByUser = signal<boolean | undefined>(undefined);
  /** Changes when the user expands or collapses all, resetting each file. */
  protected readonly generation = signal(0);

  protected readonly baseBranch = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? (this.projects.find(task.projectId)?.baseBranch ?? '') : '';
  });
  protected readonly allExpanded = computed(
    () => this.expandedByUser() ?? this.changes.againstBase().length <= COLLAPSE_ABOVE_FILE_COUNT,
  );
  protected readonly visibleChanges = computed(() => {
    const filter = this.filter().trim().toLowerCase();
    const changes = this.changes.againstBase();
    return filter
      ? changes.filter((change) => change.path.toLowerCase().includes(filter))
      : changes;
  });

  protected toggleAll(): void {
    this.expandedByUser.set(!this.allExpanded());
    this.generation.update((generation) => generation + 1);
  }
}
