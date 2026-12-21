import { Injectable, computed, inject, signal } from '@angular/core';
import { TerminalRole, type LayoutNode } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { activePanes, allPanes } from '@features/layout/tab-operations';
import type { ChosenLines } from '@shared/merge-editor/merge-editor';
import { composeReviewMessage, type ReviewComment } from './review-message';

/** Lines the user is commenting on, with the comment written so far. */
export interface CommentDraft {
  path: string;
  lines: ChosenLines;
  text: string;
}

/**
 * The review comments of each task, kept until the user sends them to the
 * agent of the task in one message.
 */
@Injectable({ providedIn: 'root' })
export class ReviewCommentsStore {
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);

  readonly draft = signal<CommentDraft | undefined>(undefined);
  readonly sending = signal(false);
  private readonly byTask = signal<Record<string, ReviewComment[]>>({});
  private nextIdentifier = 0;

  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  readonly comments = computed(() => this.byTask()[this.taskId()] ?? []);

  /** The agent the review goes to: the one on screen, else the first of the task. */
  readonly agentTerminalId = computed(() => {
    const layout = this.layouts.layouts()[this.taskId()];
    if (!layout) {
      return '';
    }
    const isAgent = (pane: LayoutNode) => pane.role === TerminalRole.TerminalRoleAgent;
    const pane = activePanes(layout).find(isAgent) ?? allPanes(layout).find(isAgent);
    return pane?.paneId ?? '';
  });

  startDraft(path: string, lines: ChosenLines, text = ''): void {
    this.draft.set({ path, lines, text });
  }

  cancelDraft(): void {
    this.draft.set(undefined);
  }

  addDraft(text: string): void {
    const draft = this.draft();
    if (!draft || !text.trim()) {
      return;
    }
    const comment: ReviewComment = {
      identifier: `comment-${++this.nextIdentifier}`,
      path: draft.path,
      side: draft.lines.side,
      start: draft.lines.start,
      end: draft.lines.end,
      excerpt: draft.lines.text,
      text: text.trim(),
    };
    this.update((comments) => [...comments, comment]);
    this.draft.set(undefined);
  }

  remove(identifier: string): void {
    this.update((comments) => comments.filter((comment) => comment.identifier !== identifier));
  }

  /** Sends every comment to the agent in one message, then shows the agent. */
  async send(): Promise<void> {
    const [taskId, terminalId, comments] = [this.taskId(), this.agentTerminalId(), this.comments()];
    if (!terminalId || comments.length === 0 || this.sending()) {
      return;
    }
    this.sending.set(true);
    try {
      await ConversationsService.Send(taskId, terminalId, composeReviewMessage(comments));
      this.update(() => []);
      this.panels.closeReview();
      this.layouts.reveal(taskId, terminalId);
      this.toasts.show('Review sent to the agent', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.sending.set(false);
    }
  }

  private update(change: (comments: ReviewComment[]) => ReviewComment[]): void {
    const taskId = this.taskId();
    this.byTask.update((byTask) => ({ ...byTask, [taskId]: change(byTask[taskId] ?? []) }));
  }
}
