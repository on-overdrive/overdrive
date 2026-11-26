import { Component, effect, input, model, signal } from '@angular/core';
import { Service as WorktreesService, type Branch } from '@backend/features/worktrees';
import type { StartPoint } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';

type StartPointKind = 'base' | 'revision' | 'existingBranch';

const KIND_OPTIONS: SegmentOption<StartPointKind>[] = [
  { value: 'base', label: 'Base branch' },
  { value: 'revision', label: 'Branch or commit' },
  { value: 'existingBranch', label: 'Existing branch' },
];

/** Chooses what the worktree of a new task starts from. */
@Component({
  selector: 'app-start-point-picker',
  imports: [SegmentedControl],
  template: `
    <div class="field">
      <span class="field-label">Start from</span>
      <app-segmented-control
        [options]="kindOptions"
        [value]="kind()"
        (valueChange)="changeKind($event)"
      />
      @if (kind() === 'base') {
        <span class="field-hint"
          >A new branch from <span class="monospace">{{ baseBranch() }}</span>.</span
        >
      } @else {
        <input
          class="text-input monospace"
          list="start-point-branches"
          [placeholder]="
            kind() === 'revision' ? 'origin/feature, v2.1 or a commit' : 'feature/login'
          "
          [value]="value().value"
          (input)="value.set({ kind: kind(), value: $any($event.target).value })"
        />
        <datalist id="start-point-branches">
          @for (branch of visibleBranches(); track branch.name) {
            <option [value]="branch.name"></option>
          }
        </datalist>
      }
    </div>
  `,
})
export class StartPointPicker {
  readonly repositoryPath = input.required<string>();
  readonly baseBranch = input.required<string>();
  readonly value = model.required<StartPoint>();

  protected readonly kindOptions = KIND_OPTIONS;
  protected readonly kind = signal<StartPointKind>('base');
  private readonly branches = signal<Branch[]>([]);
  protected readonly visibleBranches = signal<Branch[]>([]);

  constructor() {
    effect(() => {
      const path = this.repositoryPath();
      if (inDesktopHost() && path) {
        void WorktreesService.Branches(path).then((branches) => {
          this.branches.set(branches ?? []);
          this.filterBranches();
        });
      }
    });
  }

  protected changeKind(kind: StartPointKind): void {
    this.kind.set(kind);
    this.value.set({ kind, value: '' });
    this.filterBranches();
  }

  private filterBranches(): void {
    const localOnly = this.kind() === 'existingBranch';
    this.visibleBranches.set(this.branches().filter((branch) => !localOnly || !branch.remote));
  }
}
