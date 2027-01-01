import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { AgentWork } from '@backend/domain';
import type { WorkOptions } from '@backend/features/agents';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { AgentPicker } from '@features/tasks/agent-picker/agent-picker';
import { ModelChoicePicker } from '@features/tasks/model-choice-picker/model-choice-picker';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PullRequestBoardStore } from '../pull-request-board-store';
import { reviewInstructions } from '../review-instructions';

/**
 * Prepares the review of a pull request by an agent: which agent and model,
 * the brief written in the context of its task, and whether it starts at once.
 * It steps aside while the settings are open, and keeps what was chosen.
 */
@Component({
  selector: 'app-review-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker, ModelChoicePicker, Icon],
  templateUrl: './review-dialog.html',
  styleUrl: './review-dialog.css',
})
export class ReviewDialog {
  private readonly store = inject(PullRequestBoardStore);
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly work = AgentWork.AgentWorkReview;

  protected readonly pullRequest = this.store.reviewing;
  /** The agents that can be given a first instruction. */
  protected readonly providers = computed(() =>
    this.agents.usable().filter((provider) => provider.supportsPrompt),
  );
  protected readonly providerIdentifier = linkedSignal(() => this.store.reviewAgent());
  /** Chosen for one review: another agent has other models. */
  protected readonly choice = linkedSignal<WorkOptions>(() => {
    this.pullRequest();
    this.providerIdentifier();
    return { model: '', effort: '' };
  });
  protected readonly instructions = linkedSignal(() => {
    const pullRequest = this.pullRequest();
    return pullRequest ? reviewInstructions(pullRequest, this.store.reviewPrompt().brief) : '';
  });
  protected readonly openElsewhere = computed(() => {
    const pullRequest = this.pullRequest();
    return pullRequest !== undefined && this.store.workspaceOf(pullRequest) !== undefined;
  });
  protected readonly startNow = signal(true);
  protected readonly starting = signal(false);

  protected async start(pullRequest: BoardPullRequest): Promise<void> {
    this.starting.set(true);
    try {
      await this.store.reviewWithAgent(pullRequest, {
        providerIdentifier: this.providerIdentifier(),
        choice: this.choice(),
        instructions: this.instructions(),
        startNow: this.startNow(),
      });
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.starting.set(false);
    }
  }

  protected editDefaultPrompt(): void {
    this.panels.openSettings('gitServer', 'Review prompt');
  }

  protected close(): void {
    this.store.reviewing.set(undefined);
  }
}
