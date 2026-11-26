import { Component, computed, inject } from '@angular/core';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { PlanUsage } from './plan-usage';

/** The bottom line: the task on screen and how many tasks wait for the user. */
@Component({
  selector: 'app-status-bar',
  imports: [PlanUsage],
  template: `
    @if (tasks.selectedTask(); as task) {
      <span class="monospace">{{ task.branch || 'preparing…' }}</span>
      @if (task.providerIdentifier) {
        <span class="separator">·</span>
        <span>{{ agents.displayName(task.providerIdentifier) }}</span>
      }
    }
    <span class="spacer"></span>
    <app-plan-usage />
    @if (attentionCount() > 0) {
      <span class="attention"
        >{{ attentionCount() }} task{{ attentionCount() > 1 ? 's' : '' }} need you</span
      >
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      height: var(--status-bar-height);
      padding: 0 var(--space-7);
      border-top: 1px solid var(--color-border);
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
    .attention {
      color: var(--color-status-waiting);
      font-weight: 600;
    }
  `,
})
export class StatusBar {
  protected readonly tasks = inject(TasksStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly attentionCount = computed(() => this.tasks.needingAttention().length);
}
