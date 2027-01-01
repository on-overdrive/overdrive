import { Component, computed, inject, signal } from '@angular/core';
import type { Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { Autofocus } from '@shared/autofocus';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { MiddleClick } from '@shared/middle-click';
import { BlueprintsStore } from '../blueprints-store';
import { FactoryStore } from '../factory-store';
import { stageIcon } from '../stage-icon';
import { WorkflowHistoryStore } from '../workflow-history-store';

/**
 * The workflows, to switch between them; a double click renames one, its cross
 * or the middle click closes it, a right click offers more.
 */
@Component({
  selector: 'app-workflow-tabs',
  imports: [Autofocus, Icon, IconButton, MiddleClick, TranslatePipe],
  templateUrl: './workflow-tabs.html',
  styleUrl: './workflow-tabs.css',
})
export class WorkflowTabs {
  protected readonly store = inject(FactoryStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);
  private readonly blueprints = inject(BlueprintsStore);
  private readonly history = inject(WorkflowHistoryStore);

  /** The workflow whose name is being written in its tab. */
  protected readonly renamed = signal('');
  protected readonly tabs = computed(() =>
    this.store.workflows().map((workflow) => ({
      workflow,
      icon: stageIcon(workflow.icon),
      current: !this.store.choosing() && workflow.id === this.store.workflow()?.id,
      count: this.store.tasks().filter((entry) => entry.workflowId === workflow.id).length,
    })),
  );

  constructor() {
    // The menu tells which ones are favorites.
    void this.history.load();
  }

  protected openMenu(event: MouseEvent, workflow: Workflow): void {
    const items: MenuItem[] = [
      { label: 'Rename', icon: 'edit', run: () => this.renamed.set(workflow.id) },
      {
        label: 'Export the workflow',
        icon: 'share',
        run: () => void this.blueprints.exportWorkflow(workflow),
      },
      {
        label: this.history.isFavorite(workflow.id)
          ? 'Remove from the favorites'
          : 'Add to the favorites',
        icon: 'star',
        run: () => void this.history.toggleFavorite(workflow.id),
      },
      {},
      { label: 'Close the workflow', icon: 'close', run: () => void this.close(workflow) },
    ];
    this.contextMenu.openAt(event, items);
  }

  protected async rename(workflow: Workflow, written: string): Promise<void> {
    // Escape, which puts the tab back, also takes the focus from the field.
    if (this.renamed() !== workflow.id) {
      return;
    }
    this.renamed.set('');
    const name = written.trim();
    if (name && name !== workflow.name) {
      await this.store.rename(workflow, name);
    }
  }

  protected async close(workflow: Workflow): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Close the workflow {name}?', { name: workflow.name }),
      message:
        'Its tasks leave the factory with it, but keep their worktrees and their agents. Open it again from “New workflow” to find them there. A workflow without tasks that you neither changed nor made a favorite is forgotten.',
      confirmLabel: 'Close the workflow',
      tone: 'primary',
    });
    if (confirmed) {
      await this.store.close(workflow.id);
    }
  }
}
