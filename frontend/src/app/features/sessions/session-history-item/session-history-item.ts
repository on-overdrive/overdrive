import { Component, computed, inject, input, output } from '@angular/core';
import type { Conversation } from '@backend/features/sessions';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeSince } from '@shared/time-since';

/** The exit code older versions recorded for an agent the user stopped. */
const STOPPED_EXIT_CODE = -1;

/** One conversation: what it is about, when it was last used, and what to do with it. */
@Component({
  selector: 'app-session-history-item',
  imports: [AgentIcon, IconButton],
  templateUrl: './session-history-item.html',
  styleUrl: './session-history-item.css',
})
export class SessionHistoryItem {
  readonly conversation = input.required<Conversation>();
  readonly canShow = input(false);
  readonly shown = output<void>();
  readonly stopped = output<void>();
  readonly resumed = output<void>();
  readonly transferred = output<void>();
  private readonly i18n = inject(I18nStore);

  protected readonly session = computed(() => this.conversation().session);
  protected readonly outcome = computed(() => {
    const { endedAt, exitCode } = this.session();
    if (!endedAt) {
      return 'running';
    }
    return exitCode && exitCode !== STOPPED_EXIT_CODE ? 'failed' : 'ended';
  });
  protected readonly title = computed(() => {
    const title = this.conversation().title;
    if (title) {
      return title;
    }
    return this.outcome() === 'running'
      ? this.i18n.t('New conversation')
      : this.i18n.t('Conversation of {date}', { date: this.dateOf(this.session().startedAt) });
  });
  /** The last thing the user wrote, unless the title already tells it. */
  protected readonly lastPrompt = computed(() => {
    const { title, lastPrompt } = this.conversation();
    return lastPrompt === title ? '' : lastPrompt;
  });
  /** How the last run went, when that tells something. */
  protected readonly outcomeLabel = computed(() => {
    switch (this.outcome()) {
      case 'running':
        return this.i18n.t('Running');
      case 'failed':
        return this.i18n.t('Failed, exit {code}', { code: this.session().exitCode ?? '' });
      default:
        return '';
    }
  });
  protected readonly lastActivity = computed(() =>
    timeSince(this.conversation().lastActivityAt, this.i18n.language()),
  );
  protected readonly lastActivityDate = computed(() =>
    this.dateOf(this.conversation().lastActivityAt),
  );

  private dateOf(moment: string): string {
    return new Date(moment).toLocaleString(this.i18n.language(), {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }
}
