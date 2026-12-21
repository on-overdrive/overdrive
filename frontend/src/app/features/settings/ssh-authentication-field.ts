import { Component, computed, input, model } from '@angular/core';
import { Authentication } from '@backend/features/sshconnections';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { savesSecret, signsInWithKey } from './ssh-connection-draft';

const PASSWORD_WARNING =
  'Dangerous: a program running under your account, agents included, could read a saved password and use the host without asking you. Prefer a key, or be asked each time.';
const PASSPHRASE_WARNING =
  'Dangerous: a program running under your account, agents included, could read a saved passphrase and use the key on every host that accepts it, without asking you. Prefer your ssh agent, or be asked each time.';

/** Chooses how a connection signs in, with its password or passphrase when it uses one. */
@Component({
  selector: 'app-ssh-authentication-field',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <div class="field-row">
      <span class="field-label">{{ 'Sign in with' | t }}</span>
      <app-segmented-control
        [options]="methods"
        [value]="withKey() ? key : authentication()"
        (valueChange)="authentication.set($event)"
      />
    </div>
    @if (withKey()) {
      <div class="field-row">
        <span class="field-label">{{ 'Passphrase' | t }}</span>
        <app-segmented-control [options]="passphrases" [(value)]="authentication" />
      </div>
    }
    @if (authentication() !== key) {
      <label class="field-row">
        <span class="field-label">{{
          (withKey() ? 'Passphrase of the key' : 'Password') | t
        }}</span>
        <input
          class="text-input"
          type="password"
          autocomplete="off"
          [placeholder]="placeholder() | t"
          [value]="password()"
          (input)="password.set($any($event.target).value)"
        />
      </label>
    }
    @if (saved()) {
      <p class="warning" role="note">{{ warning() | t }}</p>
    } @else {
      <p class="hint">{{ hint() | t }}</p>
    }
  `,
  styleUrls: ['./connection-card.css'],
  styles: `
    :host {
      display: contents;
    }
    .field-label,
    .hint {
      color: var(--color-text-muted);
    }
    p {
      margin: 0;
      font-size: var(--text-sm);
      line-height: 1.5;
    }
    .warning {
      padding: var(--space-3) var(--space-4);
      border: 1px solid var(--color-danger);
      border-radius: var(--radius-md);
      background: color-mix(in srgb, var(--color-danger) 10%, transparent);
      color: var(--color-text-strong);
    }
  `,
})
export class SSHAuthenticationField {
  readonly authentication = model.required<Authentication>();
  readonly password = model.required<string>();
  /** Whether a password is already saved for this host, or a passphrase for this key. */
  readonly stored = input(false);
  protected readonly key = Authentication.AuthenticationKey;
  protected readonly withKey = computed(() => signsInWithKey(this.authentication()));
  protected readonly saved = computed(() => savesSecret(this.authentication()));
  protected readonly methods: SegmentOption<Authentication>[] = [
    { value: this.key, label: 'Key' },
    { value: Authentication.AuthenticationAsk, label: 'Password, asked each time' },
    { value: Authentication.AuthenticationSaved, label: 'Saved password' },
  ];
  protected readonly passphrases: SegmentOption<Authentication>[] = [
    { value: this.key, label: 'No passphrase' },
    { value: Authentication.AuthenticationKeyAsk, label: 'Asked each time' },
    { value: Authentication.AuthenticationKeySaved, label: 'Saved passphrase' },
  ];
  protected readonly placeholder = computed(() => {
    if (!this.saved()) {
      return 'Only to test the connection, never saved';
    }
    if (this.stored()) {
      return 'Saved: type to replace it';
    }
    return this.withKey() ? 'Passphrase that opens the key' : 'Password of the user on the host';
  });
  protected readonly warning = computed(() =>
    this.withKey() ? PASSPHRASE_WARNING : PASSWORD_WARNING,
  );
  protected readonly hint = computed(() => {
    if (this.authentication() === this.key) {
      return 'For a key without a passphrase, or one your ssh agent holds';
    }
    return this.withKey()
      ? 'You type the passphrase each time an agent uses the host, even when allowed'
      : 'You type the password each time an agent uses the host, even when allowed';
  });
}
