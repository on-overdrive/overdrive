import { Component, inject } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ProjectShow, ProjectSort } from '../project-filter';
import { ProjectFilterStore } from '../project-filter-store';

const SHOW_LABELS: Record<ProjectShow, string> = {
  all: 'All projects',
  active: 'Active projects',
  withWorktrees: 'Projects with worktrees',
  pinned: 'Pinned projects',
};

const SORT_LABELS: Record<ProjectSort, string> = {
  custom: 'Sort in my order',
  name: 'Sort by name',
  recent: 'Sort by recent activity',
  worktrees: 'Sort by number of worktrees',
};

/** Searches the projects of the sidebar, and chooses which ones it lists and in what order. */
@Component({
  selector: 'app-project-filter-bar',
  imports: [TranslatePipe, Icon, IconButton],
  templateUrl: './project-filter-bar.html',
  styleUrl: './project-filter-bar.css',
})
export class ProjectFilterBar {
  protected readonly store = inject(ProjectFilterStore);
  private readonly contextMenu = inject(ContextMenuStore);

  protected openMenu(event: MouseEvent): void {
    const { show, sort } = this.store.filter();
    const items: MenuItem[] = [
      ...(Object.keys(SHOW_LABELS) as ProjectShow[]).map((value) => ({
        label: SHOW_LABELS[value],
        icon: value === show ? ('check' as const) : undefined,
        run: () => this.store.change({ show: value }),
      })),
      {},
      ...(Object.keys(SORT_LABELS) as ProjectSort[]).map((value) => ({
        label: SORT_LABELS[value],
        icon: value === sort ? ('check' as const) : undefined,
        run: () => this.store.change({ sort: value }),
      })),
    ];
    if (this.store.filtering() || sort !== 'custom') {
      items.push({}, { label: 'Reset the filter', icon: 'close', run: () => this.store.reset() });
    }
    this.contextMenu.openBelow(event, items);
  }
}
