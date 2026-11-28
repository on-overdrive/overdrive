import { DatePipe } from '@angular/common';
import { Component, computed, input, output } from '@angular/core';
import type { AgentSession } from '@backend/domain';
import { AgentIcon } from '@shared/agent-icon';
import { IconButton } from '@shared/icon-button';

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
/** The exit code older versions recorded for an agent the user stopped. */
const STOPPED_EXIT_CODE = -1;

/** One run of an agent: when, how long, how it ended, and what to do with it. */
@Component({
  selector: 'app-session-history-item',
  imports: [DatePipe, AgentIcon, IconButton],
  template: `
    <app-agent-icon class="agent" [provider]="session().providerIdentifier" [size]="16" />
    <div class="text">
      <div class="when">
        <span>{{ session().startedAt | date: 'MMM d, HH:mm' }}</span>
        @if (duration()) {
          <span class="duration">{{ duration() }}</span>
        }
      </div>
      <span class="outcome" [attr.data-outcome]="outcome()">{{ outcomeLabel() }}</span>
    </div>
    <div class="actions">
      @if (canShow()) {
        <app-icon-button
          icon="tab"
          label="Show its terminal"
          [size]="14"
          (pressed)="shown.emit()"
        />
      }
      @if (outcome() === 'running') {
        <app-icon-button
          icon="stop"
          label="Stop the agent"
          tone="danger"
          [size]="14"
          (pressed)="stopped.emit()"
        />
      } @else if (session().providerSessionIdentifier) {
        <app-icon-button
          icon="resume"
          label="Resume this session"
          [size]="14"
          (pressed)="resumed.emit()"
        />
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4) var(--space-5);
      border-bottom: 1px solid var(--color-border);
    }
    .agent {
      color: var(--color-text-muted);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .when {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .duration {
      color: var(--color-text-subtle);
    }
    .outcome {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .outcome[data-outcome='running'] {
      color: var(--color-status-running);
    }
    .outcome[data-outcome='failed'] {
      color: var(--color-status-failed);
    }
    .actions {
      display: flex;
      flex: none;
    }
  `,
})
export class SessionHistoryItem {
  readonly session = input.required<AgentSession>();
  readonly canShow = input(false);
  readonly shown = output<void>();
  readonly stopped = output<void>();
  readonly resumed = output<void>();

  /** How long the session lasted; zero when its end is unknown. */
  private readonly elapsed = computed(() => {
    const session = this.session();
    return session.endedAt
      ? new Date(session.endedAt).getTime() - new Date(session.startedAt).getTime()
      : 0;
  });
  protected readonly outcome = computed(() => {
    const session = this.session();
    if (!session.endedAt) {
      return 'running';
    }
    if (session.exitCode === null || session.exitCode === STOPPED_EXIT_CODE) {
      // A session ended at its start was cut short when Overdrive quit.
      return this.elapsed() > 0 ? 'stopped' : 'interrupted';
    }
    return session.exitCode === 0 ? 'ended' : 'failed';
  });
  protected readonly outcomeLabel = computed(() => {
    const resumable = this.session().providerSessionIdentifier ? ', can resume' : '';
    switch (this.outcome()) {
      case 'running':
        return 'Running';
      case 'failed':
        return `Failed, exit ${this.session().exitCode}`;
      case 'stopped':
        return `Stopped${resumable}`;
      case 'interrupted':
        return `Cut short when Overdrive quit${resumable}`;
      default:
        return `Ended${resumable}`;
    }
  });
  /** "12m" or "1h 05m" for a finished session. */
  protected readonly duration = computed(() => {
    const elapsed = this.elapsed();
    if (elapsed <= 0) {
      return '';
    }
    const hours = Math.floor(elapsed / HOUR);
    const minutes = Math.floor((elapsed % HOUR) / MINUTE);
    if (hours > 0) {
      return `${hours}h ${String(minutes).padStart(2, '0')}m`;
    }
    return minutes > 0 ? `${minutes}m` : '< 1m';
  });
}
