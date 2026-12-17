import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { AgentWork } from '@backend/domain';
import type { WorkOptions } from '@backend/features/agents';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { AgentPicker } from '@features/tasks/agent-picker';
import { ModelChoicePicker } from '@features/tasks/model-choice-picker';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PullRequestBoardStore } from './pull-request-board-store';
import { reviewInstructions } from './review-instructions';

/**
 * Prepares the review of a pull request by an agent: which agent and model,
 * the brief written in the context of its task, and whether it starts at once.
 * It steps aside while the settings are open, and keeps what was chosen.
 */
@Component({
  selector: 'app-review-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker, ModelChoicePicker, Icon],
  template: `
    @if (!panels.settingsOpen() && pullRequest(); as pullRequest) {
      <app-dialog-frame
        [title]="'Review #{number}' | t: { number: pullRequest.number }"
        [width]="620"
        (closed)="close()"
      >
        <p class="subject">{{ pullRequest.title }}</p>
        <app-agent-picker [providers]="providers()" [(value)]="providerIdentifier" />
        <app-model-choice-picker
          [providerIdentifier]="providerIdentifier()"
          [work]="work"
          [(choice)]="choice"
        />
        <div class="brief">
          <div class="brief-title">
            <label class="field-label" for="review-context">{{ 'Review context' | t }}</label>
            <button type="button" class="link" (click)="editDefaultPrompt()">
              {{ 'Edit the default prompt' | t }}
            </button>
          </div>
          <textarea
            id="review-context"
            class="input"
            rows="12"
            [value]="instructions()"
            (input)="instructions.set($any($event.target).value)"
          ></textarea>
        </div>
        @if (openElsewhere()) {
          <p class="field-hint">
            {{
              'The branch is open in another workspace: the review starts from its pushed state, on a branch of its own'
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
    .brief-title {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }
    .link {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .link:hover {
      text-decoration: underline;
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
  protected readonly panels = inject(PanelsStore);
  protected readonly work = AgentWork.AgentWorkReview;

  protected readonly pullRequest = this.store.reviewing;
  /** The agents that can be given a first instruction. */
  protected readonly providers = computed(() =>
    this.agents.providers().filter((provider) => provider.supportsPrompt),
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
