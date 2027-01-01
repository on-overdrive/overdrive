import { Component, inject } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { IconButton } from '@shared/icon-button/icon-button';
import { CompactBots } from '../compact-bots/compact-bots';
import { CompactBranches } from '../compact-branches/compact-branches';
import { CompactProjects } from '../compact-projects/compact-projects';
import { injectSidebarView } from '../sidebar-view';

/** The sidebar folded to a narrow column of tiles, for the view the user chose. */
@Component({
  selector: 'app-compact-sidebar',
  imports: [IconButton, CompactProjects, CompactBranches, CompactBots],
  templateUrl: './compact-sidebar.html',
  styleUrl: './compact-sidebar.css',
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
