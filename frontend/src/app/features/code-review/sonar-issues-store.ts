import { Injectable, computed, inject, signal } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { Service as ReviewsService, type SonarIssues } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { PanelsStore } from '@core/workspace/panels-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ReviewCommentsStore } from './review-comments-store';
import { composeSonarMessage, sonarFindings } from './sonar-findings';

/**
 * The open issues Sonar found on the branch of the task on screen: those of
 * its pull request, else the new ones of the branch. They can go to the
 * agent of the task in one message.
 */
@Injectable({ providedIn: 'root' })
export class SonarIssuesStore {
  private readonly tasks = inject(TasksStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly comments = inject(ReviewCommentsStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);

  readonly connected = computed(() => this.reviews.configuration().sonar.hasToken);
  readonly loading = signal(false);
  readonly sending = signal(false);
  readonly failure = signal('');
  private readonly byTask = signal<Record<string, SonarIssues>>({});

  /** The open pull request of the task on screen, analysed instead of its branch. */
  private readonly pullRequestNumber = computed(() => {
    const task = this.tasks.selectedTask();
    const pullRequest = task ? this.reviews.reviewOf(task.id)?.pullRequest : undefined;
    const open = pullRequest?.state === 'open' || pullRequest?.state === 'draft';
    return open ? pullRequest.number : 0;
  });

  /** What the issues are read for: the task, its branch and its pull request. */
  readonly target = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? `${task.id}\n${task.branch}\n${this.pullRequestNumber()}` : '';
  });

  readonly issues = computed(() => this.byTask()[this.tasks.selectedTask()?.id ?? '']);
  readonly findings = computed(() => sonarFindings(this.issues()?.issues ?? []));
  readonly count = computed(() => this.issues()?.total ?? 0);
  /** How many issues Sonar sent, fewer than count when there are many. */
  readonly listed = computed(() => this.issues()?.issues?.length ?? 0);

  async load(): Promise<void> {
    const task = this.tasks.selectedTask();
    if (!task || task.branch === '' || !this.connected() || this.loading()) {
      return;
    }
    this.loading.set(true);
    this.failure.set('');
    try {
      const issues = await ReviewsService.SonarIssues({
        projectId: task.projectId,
        worktreePath: task.worktreePath,
        branch: task.branch,
        pullRequestNumber: this.pullRequestNumber(),
      });
      this.byTask.update((byTask) => ({ ...byTask, [task.id]: issues }));
    } catch (error) {
      this.failure.set(readFailure(error).message);
    } finally {
      this.loading.set(false);
    }
  }

  /** Sends every issue to the agent in one message, then shows the agent. */
  async send(): Promise<void> {
    const task = this.tasks.selectedTask();
    const terminalId = this.comments.agentTerminalId();
    const issues = this.issues()?.issues ?? [];
    if (!task || !terminalId || issues.length === 0 || this.sending()) {
      return;
    }
    this.sending.set(true);
    try {
      await ConversationsService.Send(
        task.id,
        terminalId,
        composeSonarMessage(issues, this.issues()?.url ?? ''),
      );
      this.panels.closeReview();
      this.layouts.reveal(task.id, terminalId);
      this.toasts.show('Sonar issues sent to the agent', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.sending.set(false);
    }
  }
}
