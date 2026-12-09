import { Component, computed, inject, signal } from '@angular/core';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { UpdateStore } from '@core/updates/update-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { UsageStore } from '@core/workspace/usage-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { StayAwakeButton } from '@features/stay-awake/stay-awake-button';
import { AttentionPanel } from './attention-panel';
import { NotificationButton } from './notification-button';
import { PlanUsage } from './plan-usage';
import { PluginStatusItems } from './plugin-status-items';
import { SSHTunnelsPanel } from './ssh-tunnels-panel';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { friendlyModelName } from '@shared/model-names';

/**
 * The bottom line: the task on screen, how many tasks wait for the user and,
 * in the corner, the notifications and whether the computer stays awake.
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
    StayAwakeButton,
    NotificationButton,
  ],
  template: `
    @if (tasks.selectedTask(); as task) {
      <span class="item branch monospace"
        ><app-icon name="branch" [size]="13" />{{ task.branch || ('preparing…' | t) }}</span
      >
    }
    <span class="spacer"></span>
    @if (usage()?.model; as model) {
      <span class="item" [attr.title]="model">{{ modelName(model) }}</span>
    }
    @if (usage()?.effort; as effort) {
      <span class="item separator">·</span>
      <span class="item">{{ 'effort {level}' | t: { level: effort } }}</span>
      <span class="item separator">·</span>
    }
    @if (globalRuns.visibleRuns().length > 0 && !globalRuns.open()) {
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
    @if (ssh.tunnels().length > 0) {
      <button type="button" class="ports" (click)="tunnelsOpen.set(true)">
        {{
          (ssh.tunnels().length === 1 ? '1 SSH tunnel' : '{count} SSH tunnels')
            | t: { count: ssh.tunnels().length }
        }}
      </button>
    }
    <app-plugin-status-items />
    <button type="button" class="ports" (click)="panels.portsOpen.set(true)">
      <app-icon name="ports" [size]="13" />{{ 'Ports' | t }}
    </button>
    @if (updates.hint(); as hint) {
      <button type="button" class="update" (click)="updates.openDialog()">
        {{ hint | t }}
      </button>
    }
    <app-plan-usage />
    @if (attentionCount() > 0) {
      <button type="button" class="attention" (click)="openAttention()">
        {{
          (attentionCount() > 1 ? '{count} tasks need you' : '1 task needs you')
            | t: { count: attentionCount() }
        }}
      </button>
    }
    <app-notification-button />
    <app-stay-awake-button />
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
    .separator {
      color: var(--color-text-subtle);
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
  /** What the focused agent reports, or the agent of the task that reported last. */
  protected readonly usage = computed(() => {
    const taskId = this.tasks.selectedTask()?.id;
    return taskId
      ? this.usageStore.forAgent(taskId, this.layouts.focusedPane()[taskId] ?? '')
      : undefined;
  });
  private readonly usageStore = inject(UsageStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly actions = inject(WorkspaceActions);

  protected modelName(model: string): string {
    return friendlyModelName(model);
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
