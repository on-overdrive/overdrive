import { Component, computed, inject, signal } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import type { SelectMenuOption } from '@shared/select-menu/select-menu';
import { BranchSelection } from '../branch-selection';
import {
  filterBranches,
  needsReview,
  NO_FILTER,
  summarize,
  type BranchFilter,
} from '../stale-branches';
import { StaleBranchesFilters } from '../stale-branches-filters/stale-branches-filters';
import { StaleBranchesProject } from '../stale-branches-project/stale-branches-project';
import { StaleBranchesReview } from '../stale-branches-review/stale-branches-review';
import { StaleBranchesStore } from '../stale-branches-store';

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
    StaleBranchesFilters,
    StaleBranchesProject,
    StaleBranchesReview,
  ],
  templateUrl: './stale-branches-dialog.html',
  styleUrl: './stale-branches-dialog.css',
})
export class StaleBranchesDialog {
  protected readonly store = inject(StaleBranchesStore);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly noFilter = NO_FILTER;
  protected readonly step = signal<'choose' | 'review'>('choose');
  protected readonly filter = signal<BranchFilter>(NO_FILTER);
  protected readonly acknowledged = signal(false);

  protected readonly shown = computed(() => filterBranches(this.store.stale(), this.filter()));
  protected readonly selection = new BranchSelection(this.store.stale, this.shown);
  protected readonly selected = this.selection.selected;
  protected readonly projectOptions = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.store.stale().map(({ projectId }) => ({
      value: projectId,
      label: this.projects.find(projectId)?.name ?? '',
    })),
  ]);
  protected readonly reviewNeeded = computed(() => needsReview(this.selected()));
  protected readonly summary = computed(() => summarize(this.selected()));
  protected readonly keptPatterns = computed(() => this.store.kept().join(', ') || '—');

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
    this.selection.reset();
    if (this.store.count() === 0) {
      this.store.close();
    }
  }

  protected close(): void {
    this.step.set('choose');
    this.store.close();
  }
}
