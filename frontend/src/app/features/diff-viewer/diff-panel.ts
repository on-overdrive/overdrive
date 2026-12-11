import { Component, computed, effect, inject, signal } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffFile } from '@shared/diff/diff-file';
import type { ImageLoader } from '@shared/diff/image-preview';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { changeRows } from './change-tree';
import { DiffSummary } from './diff-summary';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Files this collapses by default, to keep long reviews readable. */
const COLLAPSE_ABOVE_FILE_COUNT = 12;
/** Files above which a filter helps find one. */
const FILTER_ABOVE_FILE_COUNT = 8;
/** Remembers whether the changes show as a tree of folders. */
const TREE_STORAGE_KEY = 'overdrive.changes-tree';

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
        <app-icon-button icon="refresh" label="Refresh" (pressed)="changes.refresh()" />
        @if (changes.againstBase().length > 0) {
          <button type="button" class="button" (click)="panels.openReview()">
            <app-icon name="review" [size]="14" />{{ 'Review' | t }}
          </button>
        }
      </div>
    </header>
    @if (changes.againstBase().length > 0) {
      <div class="toolbar">
        @if (changes.againstBase().length > filterThreshold) {
          <input
            class="text-input filter"
            type="search"
            [placeholder]="'Filter files' | t"
            [attr.aria-label]="'Filter files' | t"
            [value]="filter()"
            (input)="filter.set($any($event.target).value)"
          />
        } @else {
          <span class="spacer"></span>
        }
        <app-icon-button
          [icon]="tree() ? 'listView' : 'treeView'"
          [label]="tree() ? 'Show as a list' : 'Show as a tree'"
          [active]="tree()"
          (pressed)="toggleTree()"
        />
        @if (tree() && folderPaths().length > 0) {
          <app-icon-button
            [icon]="allFoldersCollapsed() ? 'folderOpen' : 'folder'"
            [label]="allFoldersCollapsed() ? 'Expand all folders' : 'Collapse all folders'"
            (pressed)="toggleAllFolders()"
          />
        }
        <app-icon-button
          [icon]="allExpanded() ? 'collapseAll' : 'expandAll'"
          [label]="allExpanded() ? 'Collapse all' : 'Expand all'"
          (pressed)="toggleAll()"
        />
      </div>
    }
    @if (changes.error()) {
      <p class="error">{{ changes.error() }}</p>
    }
    <div class="files">
      @if (tree()) {
        @for (
          row of rows();
          track row.kind === 'folder' ? 'folder:' + row.path : row.change.path + ':' + generation()
        ) {
          @if (row.kind === 'folder') {
            <button
              type="button"
              class="folder"
              [style.margin-left.px]="row.depth * 14"
              [attr.aria-expanded]="!collapsedFolders().has(row.path)"
              (click)="toggleFolder(row.path)"
            >
              <app-icon
                [name]="collapsedFolders().has(row.path) ? 'chevronRight' : 'chevronDown'"
                [size]="12"
              />
              <app-icon
                [name]="collapsedFolders().has(row.path) ? 'folder' : 'folderOpen'"
                [size]="14"
              />
              <span class="folder-name">{{ row.name }}</span>
              <span class="folder-counts">
                <span class="additions">+{{ row.additions }}</span>
                <span class="deletions">−{{ row.deletions }}</span>
              </span>
            </button>
          } @else {
            <app-diff-file
              [style.margin-left.px]="row.depth * 14"
              [change]="row.change"
              [startCollapsed]="!allExpanded()"
              [imageLoader]="imageLoader"
            />
          }
        }
      } @else {
        @for (change of visibleChanges(); track change.path + ':' + generation()) {
          <app-diff-file
            [change]="change"
            [startCollapsed]="!allExpanded()"
            [imageLoader]="imageLoader"
          />
        }
      }
      @if (visibleChanges().length === 0) {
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
  /**
   * Whether the files open at first, chosen once per task from how many
   * changed: a long review starts closed, and stays so as the agent adds
   * files, rather than closing everything at once on the way.
   */
  private readonly expandedAtFirst = signal<boolean | undefined>(undefined);
  protected readonly allExpanded = computed(
    () => this.expandedByUser() ?? this.expandedAtFirst() ?? true,
  );
  protected readonly tree = signal(localStorage.getItem(TREE_STORAGE_KEY) === 'true');
  protected readonly collapsedFolders = signal<ReadonlySet<string>>(new Set());
  protected readonly rows = computed(() =>
    changeRows(this.visibleChanges(), this.filter() ? new Set() : this.collapsedFolders()),
  );
  protected readonly visibleChanges = computed(() => {
    const filter = this.filter().trim().toLowerCase();
    const changes = this.changes.againstBase();
    return filter
      ? changes.filter((change) => change.path.toLowerCase().includes(filter))
      : changes;
  });

  constructor() {
    let taskId: string | undefined;
    effect(() => {
      const task = this.tasks.selectedTask();
      const count = this.changes.againstBase().length;
      if (task?.id !== taskId) {
        taskId = task?.id;
        this.expandedAtFirst.set(undefined);
        this.expandedByUser.set(undefined);
        this.collapsedFolders.set(new Set());
      }
      if (this.expandedAtFirst() === undefined && count > 0) {
        this.expandedAtFirst.set(count <= COLLAPSE_ABOVE_FILE_COUNT);
      }
    });
  }

  /** Every folder of the tree, open or not. */
  protected readonly folderPaths = computed(() =>
    changeRows(this.visibleChanges(), new Set()).flatMap((row) =>
      row.kind === 'folder' ? [row.path] : [],
    ),
  );
  protected readonly allFoldersCollapsed = computed(() => {
    const collapsed = this.collapsedFolders();
    return this.folderPaths().every((path) => collapsed.has(path));
  });

  protected toggleAllFolders(): void {
    this.collapsedFolders.set(this.allFoldersCollapsed() ? new Set() : new Set(this.folderPaths()));
  }

  protected toggleTree(): void {
    this.tree.update((tree) => !tree);
    localStorage.setItem(TREE_STORAGE_KEY, String(this.tree()));
  }

  protected toggleFolder(path: string): void {
    const folders = new Set(this.collapsedFolders());
    if (folders.has(path)) {
      folders.delete(path);
    } else {
      folders.add(path);
    }
    this.collapsedFolders.set(folders);
  }

  protected toggleAll(): void {
    this.expandedByUser.set(!this.allExpanded());
    this.generation.update((generation) => generation + 1);
  }
}
