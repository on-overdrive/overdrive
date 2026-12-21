import { Component, input, model } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import type { BranchFilter } from '../stale-branches';

const STATUS_OPTIONS: SegmentOption<BranchFilter['status']>[] = [
  { value: 'all', label: 'All' },
  { value: 'merged', label: 'Merged' },
  { value: 'unmerged', label: 'Not merged' },
];

const LOCATION_OPTIONS: SegmentOption<BranchFilter['location']>[] = [
  { value: 'all', label: 'All' },
  { value: 'local', label: 'Local' },
  { value: 'remote', label: 'Remote' },
];

/** The filters of the old branches: words, merged or not, where, and which project. */
@Component({
  selector: 'app-stale-branches-filters',
  imports: [Icon, TranslatePipe, SegmentedControl, SelectMenu],
  templateUrl: './stale-branches-filters.html',
  styleUrl: './stale-branches-filters.css',
})
export class StaleBranchesFilters {
  readonly filter = model.required<BranchFilter>();
  /** The projects to filter by, the first one standing for all of them. */
  readonly projectOptions = input<SelectMenuOption<string>[]>([]);
  protected readonly statusOptions = STATUS_OPTIONS;
  protected readonly locationOptions = LOCATION_OPTIONS;

  protected change(change: Partial<BranchFilter>): void {
    this.filter.update((filter) => ({ ...filter, ...change }));
  }
}
