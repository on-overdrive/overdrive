import { Component, computed, inject, signal } from '@angular/core';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { UpdateStore } from '@core/updates/update-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { UsageStore } from '@core/workspace/usage-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { AttentionPanel } from './attention-panel';
import { PlanUsage } from './plan-usage';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The bottom line: the task on screen and how many tasks wait for the user. */
@Component({
  selector: 'app-status-bar',
  imports: [TranslatePipe, PlanUsage, AttentionPanel],
  template: `
    @if (tasks.selectedTask(); as task) {
      <span class="monospace">{{ task.branch || ('preparing…' | t) }}</span>
    }
    <span class="spacer"></span>
    @if (usage()?.model; as model) {
      <span>{{ model }}</span>
    }
    @if (usage()?.effort; as effort) {
      <span class="separator">·</span>
      <span>{{ 'effort {level}' | t: { level: effort } }}</span>
      <span class="separator">·</span>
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
    <button type="button" class="ports" (click)="panels.portsOpen.set(true)">
      {{ 'Ports' | t }}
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
    @if (attentionOpen()) {
      <app-attention-panel (closed)="attentionOpen.set(false)" />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      height: var(--status-bar-height);
      padding: 0 var(--space-7);
      background: var(--color-window);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .separator {
      color: var(--color-text-subtle);
    }
    .spacer {
      flex: 1;
    }
    .attention,
    .ports,
    .scripts,
    .update {
      display: inline-flex;
      align-items: center;
      height: 22px;
      padding: 0 var(--space-4);
      line-height: 1;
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
