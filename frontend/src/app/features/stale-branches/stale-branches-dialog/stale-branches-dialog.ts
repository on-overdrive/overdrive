import { Component, computed, inject, signal } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import {
  branchKey,
  branchLabel,
  filterBranches,
  needsReview,
  NO_FILTER,
  summarize,
  type BranchFilter,
  type ProjectBranch,
} from '../stale-branches';
import { StaleBranchRow } from '../stale-branch-row/stale-branch-row';
import { StaleBranchesReview } from '../stale-branches-review/stale-branches-review';
import { StaleBranchesStore } from '../stale-branches-store';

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

/**
 * Helps clean up the branches without a commit for a while. Only merged
 * branches are ticked at first; any other selection goes through a review
 * that says what would be lost, and a deletion can be undone right after.
 */
@Component({
  selector: 'app-stale-branches-dialog',
  imports: [
    TranslatePipe,
    DialogFrame,
    Icon,
    ProjectAvatar,
    SegmentedControl,
    SelectMenu,
    StaleBranchRow,
    StaleBranchesReview,
  ],
  templateUrl: './stale-branches-dialog.html',
  styleUrl: './stale-branches-dialog.css',
})
export class StaleBranchesDialog {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly statusOptions = STATUS_OPTIONS;
  protected readonly locationOptions = LOCATION_OPTIONS;
  protected readonly noFilter = NO_FILTER;
  protected readonly label = branchLabel;

  protected readonly step = signal<'choose' | 'review'>('choose');
  protected readonly filter = signal<BranchFilter>(NO_FILTER);
  protected readonly acknowledged = signal(false);
  /** Choices the user made; the others follow whether the branch is merged. */
  private readonly choices = signal<Record<string, boolean>>({});

  protected readonly shown = computed(() => filterBranches(this.store.stale(), this.filter()));
  protected readonly projectOptions = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.store.stale().map(({ projectId }) => ({
      value: projectId,
      label: this.projects.find(projectId)?.name ?? '',
    })),
  ]);
  /** Every selected branch, the filtered out ones included: they go too. */
  protected readonly selected = computed<ProjectBranch[]>(() =>
    this.store
      .stale()
      .flatMap(({ projectId, branches }) =>
        branches
          .filter((branch) => this.isSelected(projectId, branch))
          .map((branch) => ({ projectId, branch })),
      ),
  );
  protected readonly hiddenSelected = computed(() => {
    const shown = new Set(
      this.shown().flatMap(({ projectId, branches }) =>
        branches.map((branch) => branchKey(projectId, branch)),
      ),
    );
    return this.selected().filter(
      ({ projectId, branch }) => !shown.has(branchKey(projectId, branch)),
    ).length;
  });
  protected readonly reviewNeeded = computed(() => needsReview(this.selected()));
  protected readonly summary = computed(() => summarize(this.selected()));
  protected readonly keptPatterns = computed(() => this.store.kept().join(', ') || '—');

  protected setFilter(change: Partial<BranchFilter>): void {
    this.filter.update((filter) => ({ ...filter, ...change }));
  }

  protected isSelected(projectId: string, branch: StaleBranch): boolean {
    return this.choices()[branchKey(projectId, branch)] ?? branch.merged;
  }

  protected toggle(projectId: string, branch: StaleBranch, selected: boolean): void {
    this.choices.update((choices) => ({ ...choices, [branchKey(projectId, branch)]: selected }));
  }

  protected allSelected(projectId: string, branches: StaleBranch[]): boolean {
    return branches.every((branch) => this.isSelected(projectId, branch));
  }

  protected someSelected(projectId: string, branches: StaleBranch[]): boolean {
    return (
      !this.allSelected(projectId, branches) &&
      branches.some((branch) => this.isSelected(projectId, branch))
    );
  }

  /** Ticks or unticks every branch shown of a project. */
  protected selectAll(projectId: string, branches: StaleBranch[], selected: boolean): void {
    this.choices.update((choices) => {
      const next = { ...choices };
      for (const branch of branches) {
        next[branchKey(projectId, branch)] = selected;
      }
      return next;
    });
  }

  /** Merged local branches go at once; anything else is reviewed first. */
  protected async next(): Promise<void> {
    if (this.reviewNeeded()) {
      this.acknowledged.set(false);
      this.step.set('review');
      return;
    }
    await this.deleteSelected();
  }

  protected async deleteSelected(): Promise<void> {
    await this.store.delete(this.selected());
    this.step.set('choose');
    this.choices.set({});
    if (this.store.count() === 0) {
      this.store.close();
    }
  }

  protected close(): void {
    this.step.set('choose');
    this.store.close();
  }
}
