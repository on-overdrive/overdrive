import { Component, inject } from '@angular/core';
import type { Branch } from '@backend/features/sourcecontrol';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { BranchMenu } from '@core/workspace/branch-menu';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { BranchButton } from '@shared/branch-button/branch-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The branch the changes are compared with, chosen from a menu. */
@Component({
  selector: 'app-comparison-base',
  imports: [BranchButton, TranslatePipe],
  template: `<app-branch-button
    [branch]="changes.baseBranch()"
    [hint]="'Choose the branch to compare with' | t"
    (pressed)="choose($event)"
  />`,
  styles: `
    :host {
      display: inline-flex;
    }
  `,
})
export class ComparisonBase {
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly tasks = inject(TasksStore);
  private readonly branchMenu = inject(BranchMenu);

  /** Lists the default base first, then every other branch. */
  protected async choose(button: HTMLElement): Promise<void> {
    const worktreePath = this.tasks.selectedTask()?.worktreePath;
    if (!worktreePath) {
      return;
    }
    const defaultBase = this.changes.defaultBaseBranch();
    const leading = defaultBase ? [this.item(defaultBase, defaultBase, 'default')] : [];
    await this.branchMenu.open(
      button,
      worktreePath,
      (branch) => this.itemOf(branch, defaultBase),
      leading,
    );
  }

  private itemOf(branch: Branch, defaultBase: string): MenuItem | undefined {
    // A branch without a local copy is only known by its remote name.
    const revision = branch.remote || branch.name;
    return revision === defaultBase ? undefined : this.item(branch.name, revision, branch.remote);
  }

  private item(label: string, revision: string, hint: string): MenuItem {
    return {
      label,
      hint,
      icon: revision === this.changes.baseBranch() ? 'check' : 'branch',
      run: () => this.changes.chooseBaseBranch(revision),
    };
  }
}
