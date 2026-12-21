import { Component, computed, inject, signal } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { ALWAYS_KEPT_BRANCHES } from '@features/stale-branches/stale-branches';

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
  imports: [TranslatePipe, SegmentedControl, Icon],
  templateUrl: './stale-branches-settings-card.html',
  styleUrls: ['../settings-card.css', './stale-branches-settings-card.css'],
})
export class StaleBranchesSettingsCard {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly dayOptions = DAY_OPTIONS;
  protected readonly days = computed(() => String(this.store.days()));
  protected readonly alwaysKept = ALWAYS_KEPT_BRANCHES;
  protected readonly typed = signal('');

  protected add(): void {
    this.store.addKept(this.typed());
    this.typed.set('');
  }
}
