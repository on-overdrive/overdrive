import { Component, computed, inject } from '@angular/core';
import type { Rules } from '@backend/features/automerge';
import { AutomergeStore } from '@core/integrations/automerge-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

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
  template: `
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Automatic merge' | t }}</span>
          <span class="row-hint">{{
            'Turned on from the review card of a task: Overdrive merges the pull request once it meets these rules.'
              | t
          }}</span>
        </span>
      </div>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Approvals required' | t }}</span>
          <span class="row-hint">{{
            'Reviewers who approved the latest commit, the author left out.' | t
          }}</span>
        </span>
        <app-select-menu
          [label]="'Approvals required' | t"
          [options]="approvalOptions()"
          [value]="rules().minimumApprovals"
          (valueChange)="save({ minimumApprovals: $event })"
        />
      </div>
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Wait for passing checks' | t }}</span>
          <span class="row-hint">{{
            'Every check of the latest commit passed: none failing, none running.' | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="rules().requirePassingChecks"
          (change)="save({ requirePassingChecks: $any($event.target).checked })"
        />
      </label>
      @if (rules().requirePassingChecks) {
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Merge without any check' | t }}</span>
            <span class="row-hint">{{ 'A repository without a pipeline still merges.' | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="rules().allowWithoutChecks"
            (change)="save({ allowWithoutChecks: $any($event.target).checked })"
          />
        </label>
      }
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Wait while changes are requested' | t }}</span>
          <span class="row-hint">{{ 'A reviewer asking for changes holds the merge.' | t }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="rules().blockOnChangesRequested"
          (change)="save({ blockOnChangesRequested: $any($event.target).checked })"
        />
      </label>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Merge method' | t }}</span>
        </span>
        <app-select-menu
          [label]="'Merge method' | t"
          [options]="methodOptions()"
          [value]="rules().method"
          (valueChange)="save({ method: $event })"
        />
      </div>
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Delete the branch after the merge' | t }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="rules().deleteBranch"
          (change)="save({ deleteBranch: $any($event.target).checked })"
        />
      </label>
    </div>
  `,
  styleUrl: './settings-card.css',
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
