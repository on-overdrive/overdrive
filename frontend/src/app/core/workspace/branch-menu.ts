import { Injectable, inject } from '@angular/core';
import { Service as SourceControlService, type Branch } from '@backend/features/sourcecontrol';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';

/** Lists the branches of a worktree in a menu with a search field. */
@Injectable({ providedIn: 'root' })
export class BranchMenu {
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);

  /**
   * Shows the leading items, then the local branches, then the remote ones,
   * under a button. A branch without an item is left out.
   */
  async open(
    button: HTMLElement,
    worktreePath: string,
    itemOf: (branch: Branch) => MenuItem | undefined,
    leading: MenuItem[] = [],
  ): Promise<void> {
    let branches: Branch[];
    try {
      branches = (await SourceControlService.Branches(worktreePath)) ?? [];
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    const itemsOf = (listed: Branch[]): MenuItem[] =>
      listed.map(itemOf).filter((item) => item !== undefined);
    const groups = [
      leading,
      itemsOf(branches.filter((branch) => !branch.remote)),
      itemsOf(branches.filter((branch) => branch.remote)),
    ].filter((items) => items.length > 0);
    this.contextMenu.openUnder(
      button,
      groups.flatMap((items, index) => (index > 0 ? [{}, ...items] : items)),
      { searchPlaceholder: 'Search a branch' },
    );
  }
}
