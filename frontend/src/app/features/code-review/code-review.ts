import { Component, computed, inject } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFileEditor } from './review-file-editor';
import { ReviewFileList } from './review-file-list';
import { ReviewSidePanel } from './review-side-panel';

/**
 * The review of the task on screen: its changed files, each side by side and
 * editable, the analysis of an agent and the comments sent back to the agent.
 */
@Component({
  selector: 'app-code-review',
  imports: [
    TranslatePipe,
    IconButton,
    KeyboardHint,
    ReviewFileList,
    ReviewFileEditor,
    ReviewSidePanel,
  ],
  host: { '(keydown.escape)': 'closeOnEscape($event)' },
  template: `
    <header>
      <h2>{{ 'Review' | t }}</h2>
      <span class="subtitle">
        {{ task()?.branch }} → <span class="monospace">{{ baseBranch() }}</span> ·
        {{ '{count} files' | t: { count: changes.againstBase().length } }}
      </span>
      <span class="spacer"></span>
      <button
        type="button"
        class="button primary"
        [disabled]="!canSend()"
        [title]="(comments.agentTerminalId() ? '' : 'No agent runs in this task') | t"
        (click)="comments.send()"
      >
        {{ 'Send the review ({count})' | t: { count: comments.comments().length } }}
      </button>
      <app-icon-button icon="refresh" label="Refresh" (pressed)="changes.refresh()" />
      <app-icon-button icon="close" label="Close the review" (pressed)="panels.closeReview()" />
      <app-keyboard-hint shortcut="Mod+Shift+R" />
    </header>
    @if (changes.error()) {
      <p class="error">{{ changes.error() }}</p>
    }
    <div class="columns">
      <app-review-file-list />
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
  private readonly tasks = inject(TasksStore);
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

  /** Escape closes the review unless the editor or the composer used it. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.panels.closeReview();
    }
  }
}
