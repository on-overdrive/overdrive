import { Component, computed, effect, inject, input, viewChild } from '@angular/core';
import { ChangeTreePreference } from '@shared/diff/change-tree-preference';
import { Icon } from '@shared/icon/icon';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { ResizeHandle } from '@shared/resize-handle/resize-handle';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { ReviewCommentsStore, type ChangeRequest } from './review-comments-store';
import { ReviewFileEditor } from './review-file-editor/review-file-editor';
import { ReviewFileList } from './review-file-list/review-file-list';
import { ReviewFilesStore, type DiffStyle, type ReviewLayout } from './review-files-store';
import { ReviewSidePanel } from './review-side-panel/review-side-panel';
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
  templateUrl: './code-review.html',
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

  /** What asking for changes does to the task, for one that goes through stages. */
  readonly changeRequest = input<ChangeRequest>();

  constructor() {
    effect(() => this.comments.changeRequest.set(this.changeRequest()));
    // The review is of one project: going to another one leaves it.
    const projectId = this.task()?.projectId;
    effect(() => {
      if (this.task()?.projectId !== projectId) {
        this.panels.leaveReview();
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
