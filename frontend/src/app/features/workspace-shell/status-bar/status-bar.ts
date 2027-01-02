import { Component, computed, inject, signal } from '@angular/core';
import { TaskKind } from '@backend/domain';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { UpdateStore } from '@core/updates/update-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { StayAwakeButton } from '@features/stay-awake/stay-awake-button/stay-awake-button';
import { AttentionPanel } from '../attention-panel/attention-panel';
import { NotificationButton } from '../notification-button/notification-button';
import { PlanUsage } from '../plan-usage/plan-usage';
import { PluginStatusItems } from '../plugin-status-items/plugin-status-items';
import { RemoteControlButton } from '../remote-control-button/remote-control-button';
import { SSHTunnelsPanel } from '../ssh-tunnels-panel/ssh-tunnels-panel';
import { STATUS_BAR_ITEMS, StatusBarItemsStore } from '../status-bar-items-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/**
 * The bottom line: the task on screen, how many tasks wait for the user and,
 * in the corner, the remote control of Claude Code, the notifications and
 * whether the computer stays awake. A right click chooses what it shows.
 */
@Component({
  selector: 'app-status-bar',
  imports: [
    TranslatePipe,
    Icon,
    PlanUsage,
    PluginStatusItems,
    AttentionPanel,
    SSHTunnelsPanel,
    RemoteControlButton,
    StayAwakeButton,
    NotificationButton,
    ShortcutPopupTrigger,
  ],
  host: { '(contextmenu)': 'openMenu($event)' },
  templateUrl: './status-bar.html',
  styleUrl: './status-bar.css',
})
export class StatusBar {
  protected readonly tasks = inject(TasksStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly globalRuns = inject(GlobalRunsStore);
  protected readonly updates = inject(UpdateStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly attentionCount = computed(() => this.tasks.needingAttention().length);
  protected readonly attentionOpen = signal(false);
  protected readonly ssh = inject(SSHConnectionsStore);
  protected readonly tunnelsOpen = signal(false);
  protected readonly items = inject(StatusBarItemsStore);
  private readonly selection = inject(SelectionStore);
  private readonly projects = inject(ProjectsStore);
  /** The task on screen: none while a bot takes its place. */
  protected readonly task = computed(() =>
    this.selection.botId() ? undefined : this.tasks.selectedTask(),
  );
  /** The project and the title of the task; the project alone for its own folder. */
  protected readonly taskName = computed(() => {
    const task = this.task();
    const project = task && this.projects.find(task.projectId)?.name;
    const title = task?.kind === TaskKind.TaskKindMain ? '' : task?.title;
    return [project, title].filter(Boolean).join(' · ');
  });
  private readonly actions = inject(WorkspaceActions);
  private readonly contextMenu = inject(ContextMenuStore);

  /** Offers to show or hide each item. */
  protected openMenu(event: MouseEvent): void {
    const bar = event.currentTarget as HTMLElement;
    // The cup has a right click of its own, and the panels opened from the
    // bar, above it, are not the bar.
    if (event.defaultPrevented || event.clientY < bar.getBoundingClientRect().top) {
      return;
    }
    this.showMenu(event);
  }

  private showMenu(event: MouseEvent): void {
    // The menu stays open, to choose several items in a row.
    const choice = (change: () => void) => () => {
      change();
      this.showMenu(event);
    };
    const entries: MenuItem[] = STATUS_BAR_ITEMS.map(({ identifier, label }) => ({
      label,
      icon: this.items.isShown(identifier) ? 'check' : undefined,
      run: choice(() => this.items.toggle(identifier)),
    }));
    this.contextMenu.openAt(event, [
      ...entries,
      {},
      {
        label: 'Show everything',
        disabled: this.items.hidden().size === 0,
        run: choice(() => this.items.showAll()),
      },
    ]);
  }

  /** One task: go to its agent. Several: list them. */
  protected openAttention(): void {
    const waiting = this.tasks.needingAttention();
    if (waiting.length === 1) {
      void this.actions.jumpTo(waiting[0]);
    } else {
      this.attentionOpen.set(true);
    }
  }
}
