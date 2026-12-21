import { Component, computed, effect, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SharedFoldersStore } from '@core/workspace/shared-folders-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { LayoutsStore } from '../layouts-store';
import { allPanes } from '../tab-operations';

/**
 * Tells, above an agent at work, that others work in the same folder, and
 * whether Overdrive put them in touch. A click shows the other agent.
 */
@Component({
  selector: 'app-shared-folder-link',
  imports: [Icon, TranslatePipe],
  templateUrl: './shared-folder-link.html',
  styleUrl: './shared-folder-link.css',
})
export class SharedFolderLink {
  readonly task = input.required<Task>();
  readonly terminalId = input.required<string>();

  private readonly folders = inject(SharedFoldersStore);
  private readonly statuses = inject(AgentStatusesStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly agents = inject(AgentsStore);
  private readonly contextMenu = inject(ContextMenuStore);

  /** Only the agents a tab shows: a click leads to them. */
  protected readonly neighbours = computed(() => {
    const layout = this.layouts.layouts()[this.task().id];
    if (!layout) {
      return [];
    }
    const terminalIds = this.folders.neighboursOf(this.task().id, this.terminalId());
    return allPanes(layout).filter((pane) => terminalIds.includes(pane.paneId ?? ''));
  });
  protected readonly names = computed(() =>
    this.neighbours().map((pane) =>
      this.agents.displayName(pane.providerIdentifier || this.task().providerIdentifier),
    ),
  );
  protected readonly inSync = computed(() =>
    this.neighbours().some((pane) => this.folders.inSync(this.terminalId(), pane.paneId ?? '')),
  );
  protected readonly label = computed(() => {
    const several = this.neighbours().length > 1;
    if (this.inSync()) {
      return several ? 'In sync with {count} agents' : 'In sync with {name}';
    }
    return several ? 'Shares the folder with {count} agents' : 'Shares the folder with {name}';
  });

  constructor() {
    effect(() => void this.statuses.load(this.task().id));
  }

  protected open(event: MouseEvent): void {
    const taskId = this.task().id;
    const items = this.neighbours().map((pane, position) => ({
      label: this.names()[position],
      icon: 'agent' as const,
      run: () => void this.layouts.reveal(taskId, pane.paneId ?? ''),
    }));
    if (items.length === 1) {
      items[0].run();
      return;
    }
    this.contextMenu.openBelow(event, items);
  }
}
