import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import {
  DEFAULT_REVIEW_BRIEF,
  REVIEW_PLACEHOLDERS,
  REVIEW_PROMPT,
} from '@features/pull-request-board/review-instructions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** What an agent reviewing a pull request from the board is told. */
@Component({
  selector: 'app-review-prompt-card',
  imports: [TranslatePipe],
  template: `
    <div class="card">
      <div class="row stacked">
        <span class="row-text">
          <span class="row-label">{{ 'Review prompt' | t }}</span>
          <span class="row-hint">{{
            'The context of the task of an agent reviewing a pull request from the board. The placeholders take the values of the pull request:'
              | t
          }}</span>
          <span class="placeholders">
            @for (placeholder of placeholders; track placeholder) {
              <code>{{ '{' + placeholder + '}' }}</code>
            }
          </span>
        </span>
        <textarea
          class="input"
          rows="14"
          spellcheck="false"
          [attr.aria-label]="'Review prompt' | t"
          [value]="brief()"
          (input)="brief.set($any($event.target).value)"
        ></textarea>
      </div>
      <div class="row stacked">
        <span class="row-text">
          <span class="row-label">{{ 'First instruction' | t }}</span>
          <span class="row-hint">{{
            'What the agent is told when the review starts right away.' | t
          }}</span>
        </span>
        <textarea
          class="input"
          rows="3"
          [attr.aria-label]="'First instruction' | t"
          [value]="firstInstruction()"
          (input)="firstInstruction.set($any($event.target).value)"
        ></textarea>
      </div>
      <div class="row actions">
        <button type="button" class="button" [disabled]="isDefault()" (click)="restore()">
          {{ 'Restore the default' | t }}
        </button>
        <button
          type="button"
          class="button primary"
          [disabled]="!changed() || saving()"
          (click)="save()"
        >
          {{ 'Save' | t }}
        </button>
      </div>
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
    }
    textarea {
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      resize: vertical;
    }
    .placeholders {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
      margin-top: var(--space-2);
    }
    code {
      padding: 0 var(--space-2);
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .actions {
      justify-content: flex-end;
      gap: var(--space-3);
    }
  `,
})
export class ReviewPromptCard {
  private readonly board = inject(PullRequestBoardStore);
  private readonly toasts = inject(ToastStore);
  protected readonly placeholders = REVIEW_PLACEHOLDERS;

  private readonly saved = computed(() => {
    const prompt = this.board.reviewPrompt();
    return {
      brief: prompt.brief || DEFAULT_REVIEW_BRIEF,
      firstInstruction: prompt.firstInstruction || REVIEW_PROMPT,
    };
  });
  protected readonly brief = linkedSignal(() => this.saved().brief);
  protected readonly firstInstruction = linkedSignal(() => this.saved().firstInstruction);
  protected readonly saving = signal(false);

  protected readonly changed = computed(
    () =>
      this.brief() !== this.saved().brief ||
      this.firstInstruction() !== this.saved().firstInstruction,
  );
  protected readonly isDefault = computed(
    () =>
      this.brief().trim() === DEFAULT_REVIEW_BRIEF.trim() &&
      this.firstInstruction().trim() === REVIEW_PROMPT.trim(),
  );

  /** Puts the default texts back in the fields, to save. */
  protected restore(): void {
    this.brief.set(DEFAULT_REVIEW_BRIEF);
    this.firstInstruction.set(REVIEW_PROMPT);
  }

  protected async save(): Promise<void> {
    this.saving.set(true);
    try {
      await this.board.saveReviewPrompt({
        brief: this.brief(),
        firstInstruction: this.firstInstruction(),
      });
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }
}
