import { Component, computed, inject } from '@angular/core';
import type { BoardSettings } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/** Intervals offered for checking the pull requests, in minutes; 0 never checks. */
const INTERVAL_CHOICES = [0, 1, 3, 5, 10, 15, 30, 60];

/** Turns the pull request board on or off, and sets how it is checked. */
@Component({
  selector: 'app-pull-request-board-card',
  imports: [TranslatePipe, SelectMenu],
  template: `
    @let settings = board.settings();
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Pull request board' | t }}</span>
          <span class="row-hint">{{
            'The pull requests you wrote and the ones you review, from the title bar.' | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="settings.enabled"
          (change)="save({ enabled: $any($event.target).checked })"
        />
      </label>
      <div class="row" [class.off]="!settings.enabled">
        <span class="row-text">
          <span class="row-label">{{ 'Check the pull requests' | t }}</span>
          <span class="row-hint">{{
            'Overdrive reads your GitHub, GitLab and Gitea pull requests in the background, even when the window is not in front.'
              | t
          }}</span>
        </span>
        <app-select-menu
          [label]="'Check the pull requests' | t"
          [options]="intervalOptions()"
          [value]="settings.intervalMinutes"
          [disabled]="!settings.enabled"
          (valueChange)="save({ intervalMinutes: $event })"
        />
      </div>
      <label class="row" [class.off]="!settings.enabled">
        <span class="row-text">
          <span class="row-label">{{ 'Pull request notifications' | t }}</span>
          <span class="row-hint">{{
            'A review requested, new feedback, commits after your review, checks failing or passing, or conflicts.'
              | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="settings.notify"
          [disabled]="!settings.enabled || settings.intervalMinutes === 0"
          (change)="save({ notify: $any($event.target).checked })"
        />
      </label>
    </div>
  `,
  styleUrl: './settings-card.css',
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
