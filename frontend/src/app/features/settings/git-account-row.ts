import { Component, input, output } from '@angular/core';
import { Icon, type IconName } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Where an account stands: being tested, working, or refused. */
export type AccountStatus = 'checking' | 'connected' | 'failed';

/** An account as its row shows it. */
export interface AccountView {
  id: string;
  /** Its login, or the host of its server until it is known. */
  name: string;
  host: string;
  status: AccountStatus;
  failure: string;
  /** The command line tool lending it, such as GitHub CLI; nothing to edit then. */
  lentBy?: string;
}

const STATUS_LABELS: Record<AccountStatus, string> = {
  checking: 'Checking…',
  connected: 'Connected',
  failed: 'Connection failed',
};

/** An account of a server: its login, where it comes from and whether it works. */
@Component({
  selector: 'app-git-account-row',
  imports: [Icon, TranslatePipe],
  template: `
    <app-icon class="logo" [name]="icon()" [size]="18" />
    <span class="row-text">
      <span class="row-label">{{ account().name }}</span>
      <span class="row-hint">
        {{ account().host }}
        @if (account().lentBy; as source) {
          · {{ 'Through the {source} login' | t: { source } }}
        }
      </span>
      @if (account().failure) {
        <span class="failure">{{ account().failure }}</span>
      }
    </span>
    <span class="status" [attr.data-kind]="account().status">
      <span class="dot"></span>{{ statusLabels[account().status] | t }}
    </span>
    @if (!account().lentBy) {
      <button
        type="button"
        class="button small"
        [attr.aria-expanded]="editing()"
        (click)="toggled.emit()"
      >
        {{ (editing() ? 'Close' : 'Edit') | t }}
      </button>
    }
  `,
  host: { class: 'row' },
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-5) var(--space-6);
    }
    .logo {
      flex: none;
      color: var(--color-text-strong);
    }
    .status {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: currentColor;
    }
    .status[data-kind='connected'] {
      color: var(--color-success);
    }
    .status[data-kind='failed'],
    .failure {
      color: var(--color-danger);
    }
    .failure {
      font-size: var(--text-sm);
    }
  `,
})
export class GitAccountRow {
  readonly icon = input.required<IconName>();
  readonly account = input.required<AccountView>();
  /** Whether the form of the account is open under it. */
  readonly editing = input(false);
  readonly toggled = output();
  protected readonly statusLabels = STATUS_LABELS;
}
