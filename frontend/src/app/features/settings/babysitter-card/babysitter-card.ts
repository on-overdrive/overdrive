import { Component, computed, inject } from '@angular/core';
import { BabysitterStore } from '@core/integrations/babysitter-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** Intervals offered for checking the babysat pull requests, in minutes. */
const INTERVAL_CHOICES = [1, 3, 5, 10, 15, 30, 60];

/** How often the babysat pull requests are checked. */
@Component({
  selector: 'app-babysitter-card',
  imports: [TranslatePipe, SelectMenu],
  templateUrl: './babysitter-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
  `,
})
export class BabysitterCard {
  protected readonly babysitter = inject(BabysitterStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  // The labels follow the language, whose dictionary t reads.
  protected readonly intervalOptions = computed<SelectMenuOption<number>[]>(() =>
    INTERVAL_CHOICES.map((minutes) => ({
      value: minutes,
      label: this.i18n.t('Every {count} min', { count: minutes }),
    })),
  );

  protected async save(intervalMinutes: number): Promise<void> {
    try {
      await this.babysitter.saveSettings({ intervalMinutes });
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
