import { computed, inject, Injectable, signal } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import {
  branchKey,
  filterBranches,
  needsReview,
  NO_FILTER,
  summarize,
  type BranchFilter,
  type ProjectBranch,
} from './stale-branches';
import { StaleBranchesStore } from './stale-branches-store';

/**
 * What the dialog of the stale branches shows and which branches it would
 * delete: provided by the dialog, so each opening starts afresh. Branches
 * the user did not tick or untick follow whether they are merged.
 */
@Injectable()
export class StaleBranchesSelection {
  private readonly store = inject(StaleBranchesStore);

  readonly filter = signal<BranchFilter>(NO_FILTER);
  /** Choices the user made; the others follow whether the branch is merged. */
  private readonly choices = signal<Record<string, boolean>>({});
  /** The projects whose branches are folded away. */
  readonly folded = signal<ReadonlySet<string>>(new Set());

  readonly shown = computed(() => filterBranches(this.store.stale(), this.filter()));
  /** Every selected branch, the filtered out ones included: they go too. */
  readonly selected = computed<ProjectBranch[]>(() =>
    this.store
      .stale()
      .flatMap(({ projectId, branches }) =>
        branches
          .filter((branch) => this.isSelected(projectId, branch))
          .map((branch) => ({ projectId, branch })),
      ),
  );
  readonly hiddenSelected = computed(() => {
    const shown = new Set(
      this.shown().flatMap(({ projectId, branches }) =>
        branches.map((branch) => branchKey(projectId, branch)),
      ),
    );
    return this.selected().filter(
      ({ projectId, branch }) => !shown.has(branchKey(projectId, branch)),
    ).length;
  });
  readonly reviewNeeded = computed(() => needsReview(this.selected()));
  readonly summary = computed(() => summarize(this.selected()));

  setFilter(change: Partial<BranchFilter>): void {
    this.filter.update((filter) => ({ ...filter, ...change }));
  }

  isSelected(projectId: string, branch: StaleBranch): boolean {
    return this.choices()[branchKey(projectId, branch)] ?? branch.merged;
  }

  /** Ticks or unticks branches of a project. */
  select(projectId: string, branches: StaleBranch[], selected: boolean): void {
    this.choices.update((choices) => {
      const next = { ...choices };
      for (const branch of branches) {
        next[branchKey(projectId, branch)] = selected;
      }
      return next;
    });
  }

  /** Ticks exactly the branches, shown or not, that pass a test. */
  selectOnly(test: (branch: StaleBranch) => boolean): void {
    this.choices.set(
      Object.fromEntries(
        this.store
          .stale()
          .flatMap(({ projectId, branches }) =>
            branches.map((branch) => [branchKey(projectId, branch), test(branch)]),
          ),
      ),
    );
  }

  toggleFolded(projectId: string): void {
    this.folded.update((folded) => {
      const next = new Set(folded);
      if (!next.delete(projectId)) {
        next.add(projectId);
      }
      return next;
    });
  }

  reset(): void {
    this.choices.set({});
  }
}
