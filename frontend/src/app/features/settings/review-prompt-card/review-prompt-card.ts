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
  templateUrl: './review-prompt-card.html',
  styleUrls: ['../settings-card.css', './review-prompt-card.css'],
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
