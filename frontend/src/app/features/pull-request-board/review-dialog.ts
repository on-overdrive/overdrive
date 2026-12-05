import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentPicker } from '@features/tasks/agent-picker';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PullRequestBoardStore } from './pull-request-board-store';
import { reviewInstructions } from './review-instructions';

/**
 * Prepares the review of a pull request by an agent: which agent, the brief
 * written in the context of its task, and whether it starts at once.
 */
@Component({
  selector: 'app-review-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker, Icon],
  template: `
    @if (pullRequest(); as pullRequest) {
      <app-dialog-frame
        [title]="'Review #{number}' | t: { number: pullRequest.number }"
        [width]="620"
        (closed)="close()"
      >
        <p class="subject">{{ pullRequest.title }}</p>
        <app-agent-picker [providers]="providers()" [(value)]="providerIdentifier" />
        <label class="brief">
          <span class="field-label">{{ 'Review context' | t }}</span>
          <textarea
            class="input"
            rows="12"
            [value]="instructions()"
            (input)="instructions.set($any($event.target).value)"
          ></textarea>
        </label>
        @if (openElsewhere()) {
          <p class="field-hint">
            {{
              'The branch is open in another workspace: the review starts from its pushed state, on a branch of its own.'
                | t
            }}
          </p>
        }
        <label class="start">
          <input
            type="checkbox"
            [checked]="startNow()"
            (change)="startNow.set($any($event.target).checked)"
          />
          <span>{{ 'Start the review right away' | t }}</span>
        </label>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            [disabled]="!providerIdentifier() || !instructions().trim() || starting()"
            (click)="start(pullRequest)"
          >
            <app-icon name="sparkle" [size]="12" />
            {{
              (starting() ? 'Starting…' : startNow() ? 'Start the review' : 'Open the workspace')
                | t
            }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    p {
      margin: 0;
    }
    .subject {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .brief {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    textarea {
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      resize: vertical;
    }
    .start {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-strong);
      cursor: pointer;
    }
  `,
})
export class ReviewDialog {
  private readonly store = inject(PullRequestBoardStore);
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);

  protected readonly pullRequest = this.store.reviewing;
  /** The agents that can be given a first instruction. */
  protected readonly providers = computed(() =>
    this.agents.providers().filter((provider) => provider.supportsPrompt),
  );
  protected readonly providerIdentifier = linkedSignal(() => this.store.reviewAgent());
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
        instructions: this.instructions(),
        startNow: this.startNow(),
      });
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.starting.set(false);
    }
  }

  protected close(): void {
    this.store.reviewing.set(undefined);
  }
}
