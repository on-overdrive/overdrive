import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { Authentication } from '@backend/features/sshconnections';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import {
  SSHConnectionsStore,
  type ConnectionDraft,
} from '@core/integrations/ssh-connections-store';
import { Dialogs } from '@wailsio/runtime';
import { PanelsStore } from '@core/workspace/panels-store';
import { SSHSessionLauncher } from '@features/scripts/ssh-session-launcher';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { nameOfHost, parseSSHCommand, type ParsedSSHCommand } from './ssh-command';
import {
  EMPTY_DRAFT,
  draftChanged,
  draftOf,
  savesSecret,
  secretStored,
  signsInWithKey,
} from './ssh-connection-draft';
import { SSHAuthenticationField } from './ssh-authentication-field';
import { SSHSuggestionList } from './ssh-suggestion-list';

/** What the editor last learned: a test result or a failure to save. */
interface EditorStatus {
  text: string;
  tone: 'passed' | 'failed' | 'checking';
}

/** Edits one SSH connection: where it goes, and what agents read about it. */
@Component({
  selector: 'app-ssh-connection-editor',
  imports: [TranslatePipe, Icon, SSHSuggestionList, SSHAuthenticationField],
  template: `
    <form class="card" (submit)="$event.preventDefault(); save()" (paste)="fillFromCommand($event)">
      <div class="shortcuts">
        <p class="hint">
          {{
            'Paste an ssh command, such as ssh -p 2222 deploy@api.example.com, to fill the fields'
              | t
          }}
        </p>
        @if (!connection()) {
          <app-ssh-suggestion-list (chosen)="fill($event, nameOfHost($event.host))" />
        }
      </div>
      <label class="field-row">
        <span class="field-label">{{ 'Name' | t }}</span>
        <input
          class="text-input"
          spellcheck="false"
          [placeholder]="'prod-api' | t"
          [value]="draft().name"
          (input)="change({ name: $any($event.target).value })"
        />
      </label>
      <label class="field-row">
        <span class="field-label">{{ 'Host' | t }}</span>
        <input
          class="text-input monospace"
          spellcheck="false"
          [placeholder]="'api.example.com, or a Host of ~/.ssh/config' | t"
          [value]="draft().host"
          (input)="change({ host: $any($event.target).value })"
        />
      </label>
      <label class="field-row">
        <span class="field-label">{{ 'User' | t }}</span>
        <input
          class="text-input monospace"
          spellcheck="false"
          [placeholder]="'From your ssh configuration' | t"
          [value]="draft().user"
          (input)="change({ user: $any($event.target).value })"
        />
      </label>
      <label class="field-row">
        <span class="field-label">{{ 'Port' | t }}</span>
        <input
          class="text-input monospace"
          inputmode="numeric"
          [placeholder]="'22' | t"
          [value]="draft().port || ''"
          (input)="change({ port: +$any($event.target).value || 0 })"
        />
      </label>
      <app-ssh-authentication-field
        [authentication]="draft().authentication"
        (authenticationChange)="chooseAuthentication($event)"
        [password]="password()"
        (passwordChange)="typePassword($event)"
        [stored]="passwordStored()"
      />
      @if (signsInWithKey(draft().authentication)) {
        <label class="field-row">
          <span class="field-label">{{ 'Key file' | t }}</span>
          <span class="with-button">
            <input
              class="text-input monospace"
              spellcheck="false"
              [placeholder]="'~/.ssh/id_ed25519, or your ssh agent' | t"
              [value]="draft().identityFile"
              (input)="change({ identityFile: $any($event.target).value })"
            />
            <button type="button" class="button small ghost" (click)="chooseKeyFile()">
              {{ 'Choose…' | t }}
            </button>
          </span>
        </label>
      }
      <label class="field-row">
        <span class="field-label">{{ 'Description' | t }}</span>
        <input
          class="text-input"
          [placeholder]="'What agents may need it for' | t"
          [value]="draft().description"
          (input)="change({ description: $any($event.target).value })"
        />
      </label>
      <div class="actions">
        @if (status(); as status) {
          <span class="status" [attr.data-tone]="status.tone">{{ status.text | t }}</span>
        }
        <button
          type="button"
          class="button small"
          [disabled]="busy() || !draft().host.trim()"
          [title]="
            (dirty()
              ? 'Try these settings before saving them'
              : 'Connect to the host and run nothing'
            ) | t
          "
          (click)="test()"
        >
          <app-icon name="passed" [size]="12" /> {{ 'Test' | t }}
        </button>
        @if (draft().id) {
          <button type="button" class="button small ghost danger" (click)="remove()">
            {{ 'Delete' | t }}
          </button>
          <button
            type="button"
            class="button small"
            [disabled]="busy() || dirty()"
            [title]="'Open a terminal connected to the host' | t"
            (click)="connect()"
          >
            <app-icon name="terminal" [size]="12" /> {{ 'Connect' | t }}
          </button>
        }
        <button type="submit" class="button small primary" [disabled]="busy() || !dirty()">
          {{ 'Save' | t }}
        </button>
      </div>
    </form>
  `,
  styleUrls: ['./settings-card.css', './connection-card.css'],
  styles: `
    .shortcuts {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-3) var(--space-5);
    }
    .hint {
      flex: 1 1 16rem;
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .with-button {
      display: flex;
      gap: var(--space-3);
    }
    .with-button .text-input {
      flex: 1;
      min-width: 0;
    }
    .field-label {
      color: var(--color-text-muted);
    }
    .status {
      flex: 1;
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .status[data-tone='failed'] {
      color: var(--color-danger);
      white-space: normal;
    }
    .status[data-tone='passed'] {
      color: var(--color-success);
    }
  `,
})
export class SSHConnectionEditor {
  /** The connection to edit; undefined for a new one. */
  readonly connection = input<ConnectionDraft>();
  readonly saved = output<string>();
  readonly deleted = output<void>();

  private readonly store = inject(SSHConnectionsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly sessions = inject(SSHSessionLauncher);
  private readonly panels = inject(PanelsStore);
  protected readonly nameOfHost = nameOfHost;
  protected readonly draft = signal<ConnectionDraft>(EMPTY_DRAFT);
  protected readonly signsInWithKey = signsInWithKey;
  /** The password or the passphrase typed, kept only until it is saved or another connection shows. */
  protected readonly password = signal('');
  protected readonly passwordStored = computed(() => secretStored(this.connection(), this.draft()));
  protected readonly busy = signal(false);
  protected readonly status = signal<EditorStatus | undefined>(undefined);
  protected readonly dirty = computed(
    () =>
      draftChanged(this.connection(), this.draft()) ||
      (savesSecret(this.draft().authentication) && this.password() !== ''),
  );

  constructor() {
    // Another connection on screen starts from its saved values.
    effect(() => {
      const connection = this.connection();
      this.draft.set(draftOf(connection));
      this.password.set('');
      this.status.set(undefined);
    });
  }

  protected change(fields: Partial<ConnectionDraft>): void {
    this.draft.update((draft) => ({ ...draft, ...fields }));
    this.status.set(undefined);
  }

  protected chooseAuthentication(authentication: Authentication): void {
    if (signsInWithKey(authentication) !== signsInWithKey(this.draft().authentication)) {
      // A password is no passphrase.
      this.password.set('');
    }
    this.change({ authentication });
  }

  protected typePassword(password: string): void {
    this.password.set(password);
    this.status.set(undefined);
  }

  /** A pasted ssh command fills the host, user, port and key, and the name when empty. */
  protected fillFromCommand(event: ClipboardEvent): void {
    const parsed = parseSSHCommand(event.clipboardData?.getData('text/plain') ?? '');
    if (!parsed) {
      return;
    }
    event.preventDefault();
    this.fill(parsed, this.draft().name || nameOfHost(parsed.host));
    this.status.set({ text: 'Filled from the ssh command', tone: 'passed' });
  }

  protected fill(parsed: ParsedSSHCommand, name: string): void {
    this.change({ ...parsed, name });
  }

  protected async chooseKeyFile(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: 'Key file',
      CanChooseFiles: true,
      CanChooseDirectories: false,
      ShowHiddenFiles: true,
      Directory: await this.store.keysDirectory(),
      ButtonText: 'Choose',
    });
    if (path && !Array.isArray(path)) {
      this.change({ identityFile: path });
    }
  }

  /** Opens a terminal in the scripts panel, connected to the host, for the user. */
  protected async connect(): Promise<void> {
    const { id, name } = this.draft();
    if (await this.sessions.open(id, name)) {
      // The settings cover the scripts panel the session opens in.
      this.panels.settingsOpen.set(false);
    }
  }

  protected async save(): Promise<void> {
    this.busy.set(true);
    try {
      const saved = await this.store.save(this.draft(), this.password());
      this.password.set('');
      this.saved.emit(saved.id);
    } catch (error) {
      this.status.set({ text: readFailure(error).message, tone: 'failed' });
    } finally {
      this.busy.set(false);
    }
  }

  protected async test(): Promise<void> {
    this.busy.set(true);
    this.status.set({ text: 'Connecting…', tone: 'checking' });
    try {
      if (this.draft().id && !this.dirty()) {
        await this.store.test(this.draft().id, this.password());
      } else {
        await this.store.testSettings(this.draft(), this.password());
      }
      this.status.set({ text: 'Connected', tone: 'passed' });
    } catch (error) {
      const failure = readFailure(error);
      if (
        failure.kind === 'passphraseNeeded' &&
        this.draft().authentication === Authentication.AuthenticationKey
      ) {
        // Shows where to type the passphrase, and whether to save it.
        this.change({ authentication: Authentication.AuthenticationKeyAsk });
      }
      this.status.set({ text: failure.message, tone: 'failed' });
    } finally {
      this.busy.set(false);
    }
  }

  protected async remove(): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: 'Delete the connection?',
      message: 'Agents can no longer ask for it, and what you allowed them is forgotten',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.delete(this.draft().id);
      this.deleted.emit();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
