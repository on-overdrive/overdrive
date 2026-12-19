import { Component, input, model } from '@angular/core';
import { Authentication } from '@backend/features/sshconnections';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Chooses how a connection signs in, with its password when it uses one. */
@Component({
  selector: 'app-ssh-authentication-field',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <div class="field-row">
      <span class="field-label">{{ 'Sign in with' | t }}</span>
      <app-segmented-control [options]="options" [(value)]="authentication" />
    </div>
    @if (authentication() !== key) {
      <label class="field-row">
        <span class="field-label">{{ 'Password' | t }}</span>
        <input
          class="text-input"
          type="password"
          autocomplete="off"
          [placeholder]="
            (authentication() === ask
              ? 'Only to test the connection, never saved'
              : stored()
                ? 'Saved: type to replace it'
                : 'Password of the user on the host'
            ) | t
          "
          [value]="password()"
          (input)="password.set($any($event.target).value)"
        />
      </label>
      @if (authentication() === saved) {
        <p class="warning" role="note">
          {{
            'Dangerous: a program running under your account, agents included, could read a saved password and use the host without asking you. Prefer a key, or be asked each time.'
              | t
          }}
        </p>
      } @else {
        <p class="hint">
          {{ 'You type the password each time an agent uses the host, even when allowed' | t }}
        </p>
      }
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
  /** Whether a password is already saved for this host. */
  readonly stored = input(false);
  protected readonly key = Authentication.AuthenticationKey;
  protected readonly ask = Authentication.AuthenticationAsk;
  protected readonly saved = Authentication.AuthenticationSaved;
  protected readonly options: SegmentOption<Authentication>[] = [
    { value: this.key, label: 'Key' },
    { value: this.ask, label: 'Password, asked each time' },
    { value: this.saved, label: 'Saved password' },
  ];
}
