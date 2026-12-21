import { Component, computed, effect, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentTabsStore } from '@features/layout/agent-tabs-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { StatusDot } from '@shared/status-dot/status-dot';
import { agentMarks, type AgentMark } from '../agent-marks';
import { TaskCardItemsStore } from '../task-card-items-store';
import { taskStatusLabel } from '../task-status-label';

/**
 * The status of the agents of a task: a mark for each status, with the number
 * of agents when several share it, or only the most urgent one.
 */
@Component({
  selector: 'app-agent-status-marks',
  imports: [StatusDot],
  template: `
    @for (mark of marks(); track mark.status) {
      <span class="mark">
        <app-status-dot [status]="mark.status" [label]="labelOf(mark)" />
        @if (mark.count > 1) {
          <span class="count" aria-hidden="true">{{ mark.count }}</span>
        }
      </span>
    }
  `,
  styleUrl: './agent-status-marks.css',
})
export class AgentStatusMarks {
  readonly task = input.required<Task>();
  private readonly items = inject(TaskCardItemsStore);
  private readonly statuses = inject(AgentStatusesStore);
  private readonly agentTabs = inject(AgentTabsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly marks = computed<AgentMark[]>(() => {
    const task = this.task();
    return this.items.isShown('everyAgent')
      ? agentMarks(task.status, this.agentTabs.ofTask(task.id), this.statuses.ofTask(task.id))
      : [{ status: task.status, count: 1 }];
  });
  private readonly taskId = computed(() => this.task().id);

  constructor() {
    effect(() => {
      void this.statuses.load(this.taskId());
      void this.agentTabs.load(this.taskId());
    });
  }

  protected labelOf(mark: AgentMark): string {
    const status = this.i18n.t(taskStatusLabel(mark.status));
    return mark.count > 1
      ? this.i18n.t('{count} agents: {status}', { count: mark.count, status })
      : status;
  }
}
