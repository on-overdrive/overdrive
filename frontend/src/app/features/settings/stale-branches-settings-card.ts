import { Component, computed, inject } from '@angular/core';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';

/** The durations offered, each a number of days. */
const DAY_OPTIONS: SegmentOption<string>[] = [
  { value: '14', label: '2 weeks' },
  { value: '30', label: '1 month' },
  { value: '60', label: '2 months' },
  { value: '90', label: '3 months' },
  { value: '180', label: '6 months' },
];

/** Turns on the detection of stale branches and sets how old they are. */
@Component({
  selector: 'app-stale-branches-settings-card',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <section>
      <h3 class="card-title">{{ 'Stale branches' | t }}</h3>
      <div class="card">
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Detect stale branches' | t }}</span>
            <span class="row-hint">{{
              'Offers to delete the local and remote branches without a recent commit. Main, master, develop and the base branch are never offered.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="store.enabled()"
            (change)="store.setEnabled($any($event.target).checked)"
          />
        </label>
        @if (store.enabled()) {
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{ 'Without a commit for' | t }}</span>
              <span class="row-hint">{{ 'Days since the last commit of the branch.' | t }}</span>
            </span>
            <app-segmented-control
              [options]="dayOptions"
              [value]="days()"
              (valueChange)="store.setDays(+$event)"
            />
          </div>
        }
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
})
export class StaleBranchesSettingsCard {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly dayOptions = DAY_OPTIONS;
  protected readonly days = computed(() => String(this.store.days()));
}
