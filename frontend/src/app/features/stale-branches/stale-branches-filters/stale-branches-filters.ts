import { Component, computed, inject } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import type { BranchFilter } from '../stale-branches';
import { StaleBranchesSelection } from '../stale-branches-selection';
import { StaleBranchesStore } from '../stale-branches-store';

/**
 * Narrows the list of stale branches, each choice telling how many branches
 * it holds, and ticks them by bulk.
 */
@Component({
  selector: 'app-stale-branches-filters',
  imports: [TranslatePipe, Icon, SegmentedControl, SelectMenu],
  templateUrl: './stale-branches-filters.html',
  styleUrl: './stale-branches-filters.css',
})
export class StaleBranchesFilters {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly selection = inject(StaleBranchesSelection);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly isMerged = (branch: { merged: boolean }) => branch.merged;
  protected readonly none = () => false;

  private readonly branches = computed(() =>
    this.store.stale().flatMap(({ branches }) => branches),
  );

  protected readonly statusOptions = computed<SegmentOption<BranchFilter['status']>[]>(() => {
    const merged = this.branches().filter((branch) => branch.merged).length;
    return [
      { value: 'all', label: this.counted('Any status', this.branches().length) },
      { value: 'merged', label: this.counted('Merged', merged) },
      { value: 'unmerged', label: this.counted('Not merged', this.branches().length - merged) },
    ];
  });

  protected readonly locationOptions = computed<SegmentOption<BranchFilter['location']>[]>(() => {
    const remote = this.branches().filter((branch) => !!branch.remote).length;
    return [
      { value: 'all', label: this.i18n.t('Local and remote') },
      { value: 'local', label: this.counted('Local', this.branches().length - remote) },
      { value: 'remote', label: this.counted('Remote', remote) },
    ];
  });

  protected readonly projectOptions = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.store.stale().map(({ projectId, branches }) => ({
      value: projectId,
      label: `${this.projects.find(projectId)?.name ?? ''} (${branches.length})`,
    })),
  ]);

  /** A label followed by its number of branches, already translated. */
  private counted(label: string, count: number): string {
    return `${this.i18n.t(label)} ${count}`;
  }
}
