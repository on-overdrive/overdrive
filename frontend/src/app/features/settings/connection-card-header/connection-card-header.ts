import { Component, computed, inject, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ConnectionFields, ConnectionStatus } from '../connection';

/** The head of a connection card: the service, and whether it is connected. */
@Component({
  selector: 'app-connection-card-header',
  imports: [Icon, IconButton, TranslatePipe],
  templateUrl: './connection-card-header.html',
  styleUrl: './connection-card-header.css',
})
export class ConnectionCardHeader {
  readonly fields = input.required<ConnectionFields>();
  readonly status = input.required<ConnectionStatus>();
  /** The account the connection uses, once tested. */
  readonly account = input('');
  /** The login used when no token is saved, such as the GitHub CLI's; empty for a token. */
  readonly borrowedFrom = input('');
  /** Whether there is a connection to test. */
  readonly testable = input(false);
  readonly busy = input(false);
  readonly tested = output();
  private readonly i18n = inject(I18nStore);

  protected readonly statusText = computed(() => {
    switch (this.status()) {
      case 'checking':
        return this.i18n.t('Checking…');
      case 'connected':
        return this.i18n.t('Connected as {account}', { account: this.account() });
      case 'failed':
        return this.i18n.t('Connection failed');
      default:
        return this.i18n.t('Not connected');
    }
  });
  /** Where the connection comes from, when it is not a saved token. */
  protected readonly statusDetail = computed(() =>
    this.status() === 'connected' && this.borrowedFrom()
      ? this.i18n.t('Through the {source} login', { source: this.borrowedFrom() })
      : '',
  );
}
