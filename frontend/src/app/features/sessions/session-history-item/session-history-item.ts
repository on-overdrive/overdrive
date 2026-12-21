import { Component, computed, inject, input, output } from '@angular/core';
import type { AgentSession } from '@backend/domain';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
/** The exit code older versions recorded for an agent the user stopped. */
const STOPPED_EXIT_CODE = -1;

/** One run of an agent: when, how long, how it ended, and what to do with it. */
@Component({
  selector: 'app-session-history-item',
  imports: [AgentIcon, IconButton],
  templateUrl: './session-history-item.html',
  styleUrl: './session-history-item.css',
})
export class SessionHistoryItem {
  readonly session = input.required<AgentSession>();
  readonly canShow = input(false);
  readonly shown = output<void>();
  readonly stopped = output<void>();
  readonly resumed = output<void>();
  readonly transferred = output<void>();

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
  private readonly i18n = inject(I18nStore);
  protected readonly startedAt = computed(() =>
    new Date(this.session().startedAt).toLocaleString(this.i18n.language(), {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    }),
  );
  protected readonly outcomeLabel = computed(() => {
    const resumable = this.session().providerSessionIdentifier ? this.i18n.t(', can resume') : '';
    switch (this.outcome()) {
      case 'running':
        return this.i18n.t('Running');
      case 'failed':
        return this.i18n.t('Failed, exit {code}', { code: this.session().exitCode ?? '' });
      case 'stopped':
        return this.i18n.t('Stopped') + resumable;
      case 'interrupted':
        return this.i18n.t('Cut short when Overdrive quit') + resumable;
      default:
        return this.i18n.t('Ended') + resumable;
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
