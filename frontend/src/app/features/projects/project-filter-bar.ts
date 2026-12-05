import { Component, inject } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ProjectShow, ProjectSort } from './project-filter';
import { ProjectFilterStore } from './project-filter-store';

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
  template: `
    <label class="search">
      <app-icon name="search" [size]="12" />
      <input
        type="search"
        [attr.aria-label]="'Filter the projects' | t"
        [placeholder]="'Filter the projects' | t"
        [value]="store.filter().text"
        (input)="store.change({ text: $any($event.target).value })"
        (keydown.escape)="store.change({ text: '' })"
      />
    </label>
    <app-icon-button
      icon="filter"
      label="Show and sort the projects"
      [size]="14"
      [active]="store.filtering() || store.filter().sort !== 'custom'"
      (pressed)="openMenu($event)"
    />
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      padding: 0 var(--space-4) var(--space-3);
    }
    .search {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      height: 26px;
      padding: 0 var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-field);
      color: var(--color-text-subtle);
    }
    .search:focus-within {
      border-color: var(--color-accent);
    }
    input {
      flex: 1;
      min-width: 0;
      padding: 0;
      border: none;
      outline: none;
      background: none;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
  `,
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
