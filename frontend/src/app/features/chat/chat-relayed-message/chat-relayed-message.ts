import { Component, computed, inject, input, signal } from '@angular/core';
import { Icon, type IconName } from '@shared/icon/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { MarkdownText } from '../markdown-text/markdown-text';
import { relayedSummary, type RelayedMessage } from '../relayed-message';

const RELAYED_ICONS: Record<RelayedMessage['origin'], IconName> = {
  someone: 'agent',
  team: 'share',
  neighbour: 'refresh',
  overdrive: 'bell',
};

/**
 * A message another agent, a bot or Overdrive typed into the agent: one
 * quiet line, set apart from the words of the user, that opens on a click.
 */
@Component({
  selector: 'app-chat-relayed-message',
  imports: [Icon, MarkdownText, TranslatePipe],
  templateUrl: './chat-relayed-message.html',
  styleUrl: './chat-relayed-message.css',
})
export class ChatRelayedMessage {
  readonly message = input.required<RelayedMessage>();
  private readonly i18n = inject(I18nStore);
  protected readonly open = signal(false);
  protected readonly summary = computed(() => relayedSummary(this.message()));
  protected readonly icon = computed(() => RELAYED_ICONS[this.message().origin]);
  /** The sender, without the article the header gives it. */
  protected readonly sender = computed(() => {
    if (this.message().origin === 'neighbour') {
      return this.i18n.t('In sync with another agent');
    }
    const sender = this.message().sender.replace(/^(the|an|a) /, '');
    return sender.charAt(0).toUpperCase() + sender.slice(1);
  });
}
