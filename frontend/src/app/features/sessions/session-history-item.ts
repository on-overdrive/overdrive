import { DatePipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import type { AgentSession } from '@backend/domain';

/** One run of the agent: when, how long, how it ended. */
@Component({
  selector: 'app-session-history-item',
  imports: [DatePipe],
  template: `
    <div class="when">
      <span>{{ session().startedAt | date: 'MMM d, HH:mm' }}</span>
      <span class="outcome" [attr.data-outcome]="outcome()">{{ outcomeLabel() }}</span>
    </div>
    <span class="identifier monospace" [title]="session().providerSessionIdentifier">
      {{ session().providerSessionIdentifier || 'session not identified' }}
    </span>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding: var(--space-4);
      border-bottom: 1px solid var(--color-border);
    }
    .when {
      display: flex;
      justify-content: space-between;
      color: var(--color-text-strong);
    }
    .outcome {
      font-size: var(--text-xs);
    }
    .outcome[data-outcome='running'] {
      color: var(--color-status-running);
    }
    .outcome[data-outcome='failed'] {
      color: var(--color-status-failed);
    }
    .identifier {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
    }
  `,
})
export class SessionHistoryItem {
  readonly session = input.required<AgentSession>();
  protected readonly outcome = computed(() => {
    const session = this.session();
    if (!session.endedAt) {
      return 'running';
    }
    return session.exitCode === 0 ? 'ended' : 'failed';
  });
  protected readonly outcomeLabel = computed(() => {
    switch (this.outcome()) {
      case 'running':
        return 'running';
      case 'failed':
        return `exit ${this.session().exitCode}`;
      default:
        return 'ended';
    }
  });
}
