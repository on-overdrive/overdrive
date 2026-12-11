import { Component, computed, effect, inject, viewChild } from '@angular/core';
import { ChangeTreePreference } from '@shared/diff/change-tree-preference';
import { Icon } from '@shared/icon';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { ResizeHandle } from '@shared/resize-handle';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFileEditor } from './review-file-editor';
import { ReviewFileList } from './review-file-list';
import { ReviewFilesStore, type DiffStyle, type ReviewLayout } from './review-files-store';
import { ReviewSidePanel } from './review-side-panel';
import { orderForReview } from './review-order';
import { ReviewTriageStore } from './review-triage-store';
import { ReviewViewedStore } from './review-viewed-store';
import { ReviewWidthsStore } from './review-widths-store';

/**
 * The review of the task on screen: its changed files, each side by side and
 * editable, the analysis of an agent and the comments sent back to the agent.
 */
@Component({
  selector: 'app-code-review',
  imports: [
    TranslatePipe,
    IconButton,
    SegmentedControl,
    ReviewFileList,
    ReviewFileEditor,
    ReviewSidePanel,
    ResizeHandle,
    Icon,
  ],
  host: {
    '(keydown.escape)': 'closeOnEscape($event)',
    '(keydown)': 'searchOnShortcut($event)',
  },
  template: `
    <header>
      <h2>{{ 'Review' | t }}</h2>
      <span class="subtitle">
        {{ task()?.branch }} → <span class="monospace">{{ baseBranch() }}</span> ·
        {{ '{count} files' | t: { count: changes.againstBase().length } }}
        @if (viewed.viewedPaths().size > 0) {
          ·
          {{
            '{viewed} of {count} viewed'
              | t: { viewed: viewed.viewedPaths().size, count: changes.againstBase().length }
          }}
        }
      </span>
      <span class="spacer"></span>
      @if (widths.fileListHidden() && files.layout() === 'file') {
        <span class="stepper">
          <app-icon-button
            icon="chevronLeft"
            label="Previous file"
            [disabled]="orderedPaths().length < 2"
            (pressed)="step(-1)"
          />
          <span class="position">{{ position() }}</span>
          <app-icon-button
            icon="chevronRight"
            label="Next file"
            [disabled]="orderedPaths().length < 2"
            (pressed)="step(1)"
          />
        </span>
      }
      <app-segmented-control [options]="diffStyles" [(value)]="files.diffStyle" />
      <app-segmented-control [options]="layouts" [(value)]="files.layout" />
      <button
        type="button"
        class="button primary"
        [disabled]="!canSend()"
        [title]="(comments.agentTerminalId() ? '' : 'No agent runs in this task') | t"
        (click)="comments.send()"
      >
        <app-icon name="push" [size]="14" />
        {{ 'Send the review ({count})' | t: { count: comments.comments().length } }}
      </button>
      <app-icon-button icon="refresh" label="Refresh" (pressed)="changes.refresh()" />
      <app-icon-button icon="close" label="Close the review" (pressed)="panels.closeReview()" />
    </header>
    @if (changes.error()) {
      <p class="error">{{ changes.error() }}</p>
    }
    <div
      class="columns"
      [class.without-list]="widths.fileListHidden()"
      [style.--review-file-list-width.px]="widths.fileList()"
      [style.--review-side-width.px]="widths.sidePanel()"
    >
      @if (widths.fileListHidden()) {
        <div class="file-list-rail">
          <button
            type="button"
            [attr.title]="'Show the list of files' | t"
            [attr.aria-label]="'Show the list of files' | t"
            (click)="widths.toggleFileList()"
          >
            <app-icon name="chevronRight" [size]="14" />
          </button>
        </div>
      } @else {
        <div class="file-list-column">
          <div class="file-list-header">
            <span class="file-count">{{
              '{count} files' | t: { count: changes.againstBase().length }
            }}</span>
            <app-icon-button
              [icon]="treePreference.tree() ? 'listView' : 'treeView'"
              [label]="treePreference.tree() ? 'Show as a list' : 'Show as a tree'"
              [active]="treePreference.tree()"
              [size]="14"
              (pressed)="treePreference.toggle()"
            />
            @if (treePreference.tree() && fileList()?.folderPaths()?.length) {
              <app-icon-button
                [icon]="fileList()?.allFoldersCollapsed() ? 'folderOpen' : 'folder'"
                [label]="
                  fileList()?.allFoldersCollapsed() ? 'Expand all folders' : 'Collapse all folders'
                "
                [size]="14"
                (pressed)="fileList()?.toggleAllFolders()"
              />
            }
            <app-icon-button
              icon="chevronLeft"
              label="Hide the list of files"
              [size]="14"
              (pressed)="widths.toggleFileList()"
            />
          </div>
          <app-review-file-list />
          <app-resize-handle
            class="file-list-handle"
            [label]="'Resize the list of files' | t"
            (moved)="widths.resizeFileList($event)"
            (reset)="widths.resetFileList()"
          />
        </div>
      }
      <app-review-file-editor />
      <app-review-side-panel />
    </div>
  `,
  styleUrl: './code-review.css',
})
export class CodeReview {
  protected readonly panels = inject(PanelsStore);
  protected readonly changes = inject(WorktreeChangesStore);
  protected readonly comments = inject(ReviewCommentsStore);
  protected readonly files = inject(ReviewFilesStore);
  protected readonly viewed = inject(ReviewViewedStore);
  protected readonly widths = inject(ReviewWidthsStore);
  protected readonly treePreference = inject(ChangeTreePreference);
  protected readonly fileList = viewChild(ReviewFileList);
  protected readonly layouts: SegmentOption<ReviewLayout>[] = [
    { value: 'file', label: 'One file', icon: 'file' },
    { value: 'continuous', label: 'All files', icon: 'splitDown' },
  ];
  protected readonly diffStyles: SegmentOption<DiffStyle>[] = [
    { value: 'split', label: 'Side by side', icon: 'splitRight' },
    { value: 'unified', label: 'Unified', icon: 'diff' },
  ];
  private readonly tasks = inject(TasksStore);
  private readonly triage = inject(ReviewTriageStore);

  /** The files in the order of the list, to go through them without it. */
  protected readonly orderedPaths = computed(() =>
    orderForReview(this.changes.againstBase(), this.triage.triage()).map(
      (file) => file.change.path,
    ),
  );
  protected readonly position = computed(() => {
    const paths = this.orderedPaths();
    const index = paths.indexOf(this.files.selectedPath());
    return `${index < 0 ? '–' : index + 1} / ${paths.length}`;
  });
  private readonly projects = inject(ProjectsStore);

  protected readonly task = this.tasks.selectedTask;
  protected readonly baseBranch = computed(() => {
    const task = this.task();
    return task ? (this.projects.find(task.projectId)?.baseBranch ?? '') : '';
  });
  protected readonly canSend = computed(
    () =>
      this.comments.comments().length > 0 &&
      this.comments.agentTerminalId() !== '' &&
      !this.comments.sending(),
  );

  constructor() {
    // The review is of one project: going to another one leaves it.
    const projectId = this.task()?.projectId;
    effect(() => {
      if (this.task()?.projectId !== projectId) {
        this.panels.closeReview();
      }
    });
  }

  /** Shows the file before or after the selected one, going round. */
  protected step(direction: -1 | 1): void {
    const paths = this.orderedPaths();
    if (paths.length === 0) {
      return;
    }
    const index = paths.indexOf(this.files.selectedPath());
    const next = index < 0 ? 0 : (index + direction + paths.length) % paths.length;
    this.files.select(paths[next]);
  }

  /** Ctrl+F searches the selected file; inside an editor, the editor answers it. */
  protected searchOnShortcut(event: KeyboardEvent): void {
    const target = event.target as HTMLElement | null;
    if (matchesShortcut(event, 'Mod+F') && !target?.closest('.cm-editor')) {
      event.preventDefault();
      this.files.search();
    }
  }

  /** Escape closes the review unless the editor or the composer used it. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.panels.closeReview();
    }
  }
}
