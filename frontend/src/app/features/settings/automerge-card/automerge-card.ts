import { Component, computed, inject } from '@angular/core';
import type { Rules } from '@backend/features/automerge';
import { AutomergeStore } from '@core/integrations/automerge-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** Numbers of approvals offered. */
const APPROVAL_CHOICES = [0, 1, 2, 3, 4, 5];

/** Ways to merge, with their label in English. */
const METHOD_CHOICES: { value: string; label: string }[] = [
  { value: 'squash', label: 'Squash and merge' },
  { value: 'merge', label: 'Merge commit' },
  { value: 'rebase', label: 'Rebase and merge' },
];

/** When a pull request set to merge automatically merges, and how. */
@Component({
  selector: 'app-automerge-card',
  imports: [TranslatePipe, SelectMenu],
  templateUrl: './automerge-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
  `,
})
export class AutomergeCard {
  private readonly automerge = inject(AutomergeStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly rules = this.automerge.rules;

  // The labels follow the language, whose dictionary t reads.
  protected readonly approvalOptions = computed<SelectMenuOption<number>[]>(() =>
    APPROVAL_CHOICES.map((count) => ({
      value: count,
      label:
        count === 0
          ? this.i18n.t('No approval')
          : this.i18n.t(count === 1 ? '1 approval' : '{count} approvals', { count }),
    })),
  );
  protected readonly methodOptions = computed<SelectMenuOption<string>[]>(() =>
    METHOD_CHOICES.map((choice) => ({ value: choice.value, label: this.i18n.t(choice.label) })),
  );

  protected async save(change: Partial<Rules>): Promise<void> {
    try {
      await this.automerge.saveRules({ ...this.rules(), ...change });
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
