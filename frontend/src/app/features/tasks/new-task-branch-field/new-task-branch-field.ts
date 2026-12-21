import { Component, computed, effect, input, signal } from '@angular/core';
import type { Project } from '@backend/domain';
import type { StartPoint } from '@backend/features/tasks';
import { Service as WorktreesService, type Branch } from '@backend/features/worktrees';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { Combobox, type ComboboxOption } from '@shared/combobox/combobox';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { branchNameFor } from '../branch-naming';
import { rememberedBranchPrefix, rememberedStartPoint } from '../new-task-preferences';

/** Branches a new task usually starts from, in order of preference. */
const USUAL_START_POINTS = ['develop', 'origin/develop'];

/** The branch a new task works on, as the dialog creates it. */
export interface BranchChoice {
  startPoint: StartPoint;
  /** The new branch, empty when the task checks out an existing one. */
  branchName: string;
  /** Where the new branch starts, empty for an existing branch. */
  startedFrom: string;
}

/**
 * The branch of a new task: a new one, named after the task until edited,
 * from a start point; or an existing local branch.
 */
@Component({
  selector: 'app-new-task-branch-field',
  imports: [TranslatePipe, Combobox],
  templateUrl: './new-task-branch-field.html',
  styleUrl: './new-task-branch-field.css',
  host: { class: 'field' },
})
export class NewTaskBranchField {
  readonly project = input.required<Project>();
  /** The title of the task, which names the new branch. */
  readonly taskTitle = input('');

  private readonly branches = signal<Branch[]>([]);
  protected readonly useExistingBranch = signal(false);
  protected readonly existingBranch = signal('');
  /** The branch name typed by the user; until then it follows the title. */
  private readonly editedBranchName = signal<string | undefined>(undefined);
  protected readonly chosenStartPoint = signal<string | undefined>(undefined);

  protected readonly branchPrefix = computed(() => rememberedBranchPrefix(this.project().id));
  protected readonly branchName = computed(
    () => this.editedBranchName() ?? branchNameFor(this.taskTitle(), this.branchPrefix()),
  );
  /** The last start point of the project, else develop, else the base branch. */
  private readonly defaultStartPoint = computed(() => {
    const project = this.project();
    const names = new Set(this.branches().map((branch) => branch.name));
    const remembered = rememberedStartPoint(project.id);
    if (remembered && (names.size === 0 || names.has(remembered))) {
      return remembered;
    }
    return USUAL_START_POINTS.find((name) => names.has(name)) ?? project.baseBranch;
  });
  protected readonly startPoint = computed(
    () => this.chosenStartPoint() ?? this.defaultStartPoint(),
  );
  protected readonly startPoints = computed<ComboboxOption[]>(() =>
    this.branches().map((branch) => ({
      value: branch.name,
      detail: branch.remote ? 'remote' : undefined,
    })),
  );
  protected readonly localBranches = computed<ComboboxOption[]>(() =>
    this.branches()
      .filter((branch) => !branch.remote)
      .map((branch) => ({ value: branch.name })),
  );

  /** Whether a branch is named to start from or to check out. */
  readonly complete = computed(() =>
    this.useExistingBranch()
      ? this.existingBranch().trim() !== ''
      : this.startPoint().trim() !== '',
  );

  constructor() {
    effect(() => {
      const path = this.project().path;
      if (inDesktopHost() && path) {
        void WorktreesService.Branches(path).then((branches) => this.branches.set(branches ?? []));
      }
    });
  }

  /** The branch the task is created with. */
  choice(): BranchChoice {
    if (this.useExistingBranch()) {
      return {
        startPoint: { kind: 'existingBranch', value: this.existingBranch().trim() },
        branchName: '',
        startedFrom: '',
      };
    }
    const startPoint = this.startPoint().trim();
    return {
      // The base branch falls back to its remote when it has no local copy.
      startPoint:
        startPoint === this.project().baseBranch
          ? { kind: 'base', value: '' }
          : { kind: 'revision', value: startPoint },
      branchName: this.branchName().trim(),
      startedFrom: startPoint,
    };
  }

  protected editBranchName(name: string): void {
    this.editedBranchName.set(name.trim() === '' ? undefined : name);
  }
}
