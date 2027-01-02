import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { onMacOS } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { Icon } from '@shared/icon/icon';
import { ConnectionCardHeader } from '../connection-card-header/connection-card-header';
import { TokenPermissions } from '../token-permissions/token-permissions';
import type { ConnectionFields, ConnectionState, ConnectionStatus, Connector } from '../connection';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { isSaveShortcut } from '@shared/save-shortcut';
import { openExternalUrl } from '@core/runtime/external-link';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** A service in the settings: its connection state, and the form to change it. */
@Component({
  selector: 'app-connection-card',
  imports: [TranslatePipe, Icon, ConnectionCardHeader, TokenPermissions, ShortcutPopupTrigger],
  templateUrl: './connection-card.html',
  styleUrl: '../connection-card.css',
})
export class ConnectionCard {
  readonly fields = input.required<ConnectionFields>();
  readonly state = input.required<ConnectionState>();
  readonly connector = input.required<Connector>();
  private readonly i18n = inject(I18nStore);

  protected readonly siteUrl = signal('');
  protected readonly user = signal('');
  protected readonly token = signal('');
  protected readonly busy = signal(false);
  protected readonly statusKind = signal<ConnectionStatus>('idle');
  protected readonly account = signal('');
  protected readonly failure = signal('');
  protected readonly tokenStorage = onMacOS()
    ? 'Kept in the macOS Keychain'
    : 'Kept in a file only you can read';

  protected readonly testable = computed(
    () => this.state().saved || this.state().borrowedFrom !== undefined,
  );
  protected readonly dirty = computed(
    () =>
      this.siteUrl().trim() !== this.state().siteUrl ||
      this.user().trim() !== this.state().user ||
      this.token().trim() !== '',
  );
  protected readonly canSave = computed(() => {
    const fields = this.fields();
    return (
      this.dirty() &&
      !this.busy() &&
      (fields.siteOptional || !fields.siteLabel || this.siteUrl().trim() !== '') &&
      (!fields.userLabel || fields.userOptional || this.user().trim() !== '')
    );
  });
  protected readonly tokenPlaceholder = computed(() => {
    const state = this.state();
    if (state.hasToken) {
      return this.i18n.t('•••••••• saved — type to replace');
    }
    return state.borrowedFrom
      ? this.i18n.t('Optional, the {source} login is used', { source: state.borrowedFrom })
      : '';
  });

  constructor() {
    // The saved values fill the form, and a saved connection is tested.
    effect(() => {
      const state = this.state();
      untracked(() => {
        this.siteUrl.set(state.siteUrl);
        this.user.set(state.user);
      });
    });
    const testKey = computed(() => {
      const state = this.state();
      return `${state.saved}|${state.borrowedFrom}|${state.siteUrl}|${state.user}|${state.hasToken}`;
    });
    effect(() => {
      testKey();
      untracked(() => (this.testable() ? void this.test() : this.statusKind.set('idle')));
    });
  }

  protected async test(): Promise<void> {
    this.statusKind.set('checking');
    this.failure.set('');
    try {
      this.account.set(await this.connector().test());
      this.statusKind.set('connected');
    } catch (error) {
      // A borrowed login that does not work is simply no connection.
      if (this.state().saved) {
        this.statusKind.set('failed');
        this.failure.set(readFailure(error).message);
      } else {
        this.statusKind.set('idle');
      }
    }
  }

  protected async save(): Promise<void> {
    if (!this.canSave()) {
      return;
    }
    await this.during(async () => {
      await this.connector().save({
        siteUrl: this.siteUrl().trim(),
        user: this.user().trim(),
        token: this.token().trim(),
      });
      this.token.set('');
      await this.test();
    });
  }

  protected saveOnShortcut(event: KeyboardEvent): void {
    if (isSaveShortcut(event)) {
      event.preventDefault();
      void this.save();
    }
  }

  protected disconnect(): Promise<void> {
    return this.during(() => this.connector().disconnect());
  }

  protected openTokenPage(): void {
    const page = this.fields().tokenPage(
      this.siteUrl().trim().replace(/\/+$/, ''),
      this.user().trim(),
    );
    if (page) {
      void openExternalUrl(page);
    } else {
      this.failure.set(
        this.i18n.t('Enter the {field} first', {
          field: this.i18n.t(this.fields().siteLabel ?? 'Site').toLowerCase(),
        }),
      );
    }
  }

  private async during(operation: () => Promise<void>): Promise<void> {
    this.busy.set(true);
    this.failure.set('');
    try {
      await operation();
    } catch (error) {
      this.statusKind.set('failed');
      this.failure.set(readFailure(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}
