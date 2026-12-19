import { Component, computed, inject, input, signal } from '@angular/core';
import { Icon, type IconName } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { MarkdownText } from './markdown-text';
import { relayedSummary, type RelayedMessage } from './relayed-message';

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
  template: `
    <button
      type="button"
      class="line"
      [title]="'A message sent to the agent by another agent or by Overdrive, not by you' | t"
      [attr.aria-expanded]="open()"
      (click)="open.set(!open())"
    >
      <app-icon [name]="icon()" [size]="12" />
      <span class="sender">{{ sender() }}</span>
      @if (!open()) {
        <span class="summary">{{ summary() }}</span>
      }
      <app-icon class="chevron" [name]="open() ? 'chevronDown' : 'chevronRight'" [size]="10" />
    </button>
    @if (open()) {
      <app-markdown-text class="body" [text]="message().body" />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-self: stretch;
      border-left: 2px solid var(--color-border-strong);
    }
    .line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      padding: var(--space-1) var(--space-4);
      border: none;
      background: none;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-align: left;
      cursor: pointer;
    }
    .line:hover {
      color: var(--color-text-muted);
    }
    .sender {
      flex: none;
      max-width: 50%;
      overflow: hidden;
      color: var(--color-text-muted);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .summary {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .chevron {
      flex: none;
    }
    .body {
      padding: var(--space-2) var(--space-4) var(--space-3);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      user-select: text;
    }
  `,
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
