import { Component, computed, inject } from '@angular/core';
import type { BoardSettings } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** Intervals offered for checking the pull requests, in minutes; 0 never checks. */
const INTERVAL_CHOICES = [0, 1, 3, 5, 10, 15, 30, 60];

/** Turns the pull request board on or off, and sets how it is checked. */
@Component({
  selector: 'app-pull-request-board-card',
  imports: [TranslatePipe, SelectMenu],
  templateUrl: './pull-request-board-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .off .row-text {
      opacity: 0.55;
    }
  `,
})
export class PullRequestBoardCard {
  protected readonly board = inject(PullRequestBoardStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  // The labels follow the language, whose dictionary t reads.
  protected readonly intervalOptions = computed<SelectMenuOption<number>[]>(() => {
    return INTERVAL_CHOICES.map((minutes) => ({
      value: minutes,
      label:
        minutes === 0 ? this.i18n.t('Never') : this.i18n.t('Every {count} min', { count: minutes }),
    }));
  });

  protected async save(change: Partial<BoardSettings>): Promise<void> {
    try {
      await this.board.saveSettings({ ...this.board.settings(), ...change });
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
