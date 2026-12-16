import { Component, inject } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { IconButton } from '@shared/icon-button';
import { CompactBots } from './compact-bots';
import { CompactBranches } from './compact-branches';
import { CompactProjects } from './compact-projects';
import { injectSidebarView } from './sidebar-view';

/** The sidebar folded to a narrow column of tiles, for the view the user chose. */
@Component({
  selector: 'app-compact-sidebar',
  imports: [IconButton, CompactProjects, CompactBranches, CompactBots],
  template: `
    <header>
      <app-icon-button
        icon="sidebar"
        label="Expand the sidebar"
        (pressed)="panels.toggleCompactSidebar()"
      />
      <app-icon-button
        [attr.data-tour]="view() === 'bots' ? null : 'add-project'"
        icon="plus"
        [label]="view() === 'bots' ? 'New bot' : 'Add a project'"
        (pressed)="add($event)"
      />
    </header>
    @switch (view()) {
      @case ('branches') {
        <app-compact-branches />
      }
      @case ('bots') {
        <app-compact-bots />
      }
      @default {
        <app-compact-projects />
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: center;
      min-height: 0;
      padding-bottom: var(--space-3);
      background: var(--color-window);
    }
    header {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-4) 0 var(--space-3);
    }
  `,
})
export class CompactSidebar {
  protected readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly contextMenu = inject(ContextMenuStore);
  protected readonly view = injectSidebarView();

  /** The plus adds what the view lists: a project, or a bot. */
  protected add(event: MouseEvent): void {
    if (this.view() === 'bots') {
      this.selection.botIdForEditing.set('');
      return;
    }
    this.contextMenu.openBelow(event, this.actions.addProjectItems());
  }
}
