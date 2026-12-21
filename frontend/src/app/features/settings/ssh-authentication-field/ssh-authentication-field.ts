import { Component, computed, input, model } from '@angular/core';
import { Authentication } from '@backend/features/sshconnections';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { savesSecret, signsInWithKey } from '../ssh-connection-draft';

const PASSWORD_WARNING =
  'Dangerous: a program running under your account, agents included, could read a saved password and use the host without asking you. Prefer a key, or be asked each time.';
const PASSPHRASE_WARNING =
  'Dangerous: a program running under your account, agents included, could read a saved passphrase and use the key on every host that accepts it, without asking you. Prefer your ssh agent, or be asked each time.';

/** Chooses how a connection signs in, with its password or passphrase when it uses one. */
@Component({
  selector: 'app-ssh-authentication-field',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './ssh-authentication-field.html',
  styleUrls: ['../connection-card.css', './ssh-authentication-field.css'],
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
