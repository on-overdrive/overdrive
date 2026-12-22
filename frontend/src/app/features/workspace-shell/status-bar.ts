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
import { StayAwakeButton } from '@features/stay-awake/stay-awake-button';
import { AttentionPanel } from './attention-panel';
import { NotificationButton } from './notification-button';
import { PlanUsage } from './plan-usage';
import { PluginStatusItems } from './plugin-status-items';
import { RemoteControlButton } from './remote-control-button';
import { SSHTunnelsPanel } from './ssh-tunnels-panel';
import { STATUS_BAR_ITEMS, StatusBarItemsStore } from './status-bar-items-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';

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
  ],
  host: { '(contextmenu)': 'openMenu($event)' },
  template: `
    @if (items.isShown('task') && taskName(); as name) {
      <span class="item task" [title]="name">{{ name }}</span>
    }
    @if (items.isShown('branch') && task(); as task) {
      <span class="item branch monospace"
        ><app-icon name="branch" [size]="13" />{{ task.branch || ('preparing…' | t) }}</span
      >
    }
    <span class="spacer"></span>
    @if (items.isShown('scripts') && globalRuns.visibleRuns().length > 0 && !globalRuns.open()) {
      <button type="button" class="scripts" (click)="globalRuns.open.set(true)">
        {{
          (globalRuns.runningCount() === 0
            ? 'Scripts'
            : globalRuns.runningCount() === 1
              ? '1 script running'
              : '{count} scripts running'
          ) | t: { count: globalRuns.runningCount() }
        }}
      </button>
    }
    @if (items.isShown('tunnels') && ssh.tunnels().length > 0) {
      <button type="button" class="ports" (click)="tunnelsOpen.set(true)">
        {{
          (ssh.tunnels().length === 1 ? '1 SSH tunnel' : '{count} SSH tunnels')
            | t: { count: ssh.tunnels().length }
        }}
      </button>
    }
    @if (items.isShown('plugins')) {
      <app-plugin-status-items />
    }
    @if (items.isShown('ports')) {
      <button type="button" class="ports" (click)="panels.portsOpen.set(true)">
        <app-icon name="ports" [size]="13" />{{ 'Ports' | t }}
      </button>
    }
    @if (updates.hint(); as hint) {
      <button type="button" class="update" (click)="updates.openDialog()">
        {{ hint | t }}
      </button>
    }
    @if (items.isShown('usage')) {
      <app-plan-usage />
    }
    @if (items.isShown('attention') && attentionCount() > 0) {
      <button type="button" class="attention" (click)="openAttention()">
        {{
          (attentionCount() > 1 ? '{count} tasks need you' : '1 task needs you')
            | t: { count: attentionCount() }
        }}
      </button>
    }
    @if (items.isShown('remoteControl')) {
      <app-remote-control-button />
    }
    @if (items.isShown('notifications')) {
      <app-notification-button />
    }
    @if (items.isShown('stayAwake')) {
      <app-stay-awake-button />
    }
    @if (attentionOpen()) {
      <app-attention-panel (closed)="attentionOpen.set(false)" />
    }
    @if (tunnelsOpen() && ssh.tunnels().length > 0) {
      <app-ssh-tunnels-panel (closed)="tunnelsOpen.set(false)" />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      height: var(--status-bar-height);
      /* The panes and the sidebar keep a space-3 free below them: the bar
         centres its items between them and the bottom of the window, away
         from its sides. */
      padding: 0 var(--space-6) var(--space-3);
      background: var(--color-window);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      --status-item-height: 22px;
    }
    .spacer {
      flex: 1;
    }
    /* Every item is a box of the same height, its text centred in it, so
       labels, buttons and meters line up whatever their font. */
    .item,
    .attention,
    .ports,
    .scripts,
    .update {
      display: inline-flex;
      align-items: center;
      height: var(--status-item-height);
      line-height: 1;
      white-space: nowrap;
    }
    .branch,
    .attention,
    .ports,
    .scripts,
    .update {
      padding: 0 var(--space-4);
    }
    .task {
      display: block;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text-strong);
      font-weight: 600;
      line-height: var(--status-item-height);
      text-overflow: ellipsis;
    }
    .branch,
    .ports {
      gap: var(--space-2);
    }
    .attention {
      border: none;
      border-radius: var(--radius-sm);
      background: color-mix(in srgb, var(--color-status-waiting) 14%, transparent);
      color: var(--color-status-waiting);
      font-size: var(--text-sm);
      font-weight: 600;
      cursor: pointer;
    }
    .ports,
    .scripts {
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .ports:hover,
    .scripts:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .update {
      border: none;
      border-radius: var(--radius-sm);
      background: var(--color-accent-soft);
      color: var(--color-accent-strong);
      font-size: var(--text-sm);
      font-weight: 600;
      cursor: pointer;
    }
    .update:hover {
      background: color-mix(in srgb, var(--color-accent) 22%, transparent);
    }
    .attention:hover {
      background: color-mix(in srgb, var(--color-status-waiting) 24%, transparent);
    }
  `,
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
