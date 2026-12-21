import { computed, signal, type Signal } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { branchKey, type ProjectBranch, type ProjectStaleBranches } from './stale-branches';

/**
 * The branches ticked for deletion. Only the choices the user made are kept;
 * the other branches are ticked when merged.
 */
export class BranchSelection {
  private readonly choices = signal<Record<string, boolean>>({});
  /** Every selected branch, the filtered out ones included: they go too. */
  readonly selected: Signal<ProjectBranch[]>;
  /** How many selected branches the filters leave out of view. */
  readonly hiddenCount: Signal<number>;

  constructor(stale: Signal<ProjectStaleBranches[]>, shown: Signal<ProjectStaleBranches[]>) {
    this.selected = computed(() =>
      stale().flatMap(({ projectId, branches }) =>
        branches
          .filter((branch) => this.isSelected(projectId, branch))
          .map((branch) => ({ projectId, branch })),
      ),
    );
    this.hiddenCount = computed(() => {
      const shownKeys = new Set(
        shown().flatMap(({ projectId, branches }) =>
          branches.map((branch) => branchKey(projectId, branch)),
        ),
      );
      return this.selected().filter(
        ({ projectId, branch }) => !shownKeys.has(branchKey(projectId, branch)),
      ).length;
    });
  }

  isSelected(projectId: string, branch: StaleBranch): boolean {
    return this.choices()[branchKey(projectId, branch)] ?? branch.merged;
  }

  toggle(projectId: string, branch: StaleBranch, selected: boolean): void {
    this.choices.update((choices) => ({ ...choices, [branchKey(projectId, branch)]: selected }));
  }

  allSelected(projectId: string, branches: readonly StaleBranch[]): boolean {
    return branches.every((branch) => this.isSelected(projectId, branch));
  }

  someSelected(projectId: string, branches: readonly StaleBranch[]): boolean {
    return (
      !this.allSelected(projectId, branches) &&
      branches.some((branch) => this.isSelected(projectId, branch))
    );
  }

  /** Ticks or unticks every branch shown of a project. */
  selectAll(projectId: string, branches: readonly StaleBranch[], selected: boolean): void {
    this.choices.update((choices) => {
      const next = { ...choices };
      for (const branch of branches) {
        next[branchKey(projectId, branch)] = selected;
      }
      return next;
    });
  }

  /** Forgets the choices, once the branches went. */
  reset(): void {
    this.choices.set({});
  }
}
