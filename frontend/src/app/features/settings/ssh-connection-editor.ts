import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import {
  SSHConnectionsStore,
  type ConnectionDraft,
} from '@core/integrations/ssh-connections-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { EMPTY_DRAFT, draftChanged, draftOf } from './ssh-connection-draft';

/** What the editor last learned: a test result or a failure to save. */
interface EditorStatus {
  text: string;
  tone: 'passed' | 'failed' | 'checking';
}

/** Edits one SSH connection: where it goes, and what agents read about it. */
@Component({
  selector: 'app-ssh-connection-editor',
  imports: [TranslatePipe],
  template: `
    <form class="card" (submit)="$event.preventDefault(); save()">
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
      <label class="field-row">
        <span class="field-label">{{ 'Key file' | t }}</span>
        <input
          class="text-input monospace"
          spellcheck="false"
          [placeholder]="'~/.ssh/id_ed25519, or your ssh agent' | t"
          [value]="draft().identityFile"
          (input)="change({ identityFile: $any($event.target).value })"
        />
      </label>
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
        @if (draft().id) {
          <button type="button" class="button small ghost danger" (click)="remove()">
            {{ 'Delete' | t }}
          </button>
          <button
            type="button"
            class="button small"
            [disabled]="busy() || dirty()"
            (click)="test()"
          >
            {{ 'Test' | t }}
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
  protected readonly draft = signal<ConnectionDraft>(EMPTY_DRAFT);
  protected readonly busy = signal(false);
  protected readonly status = signal<EditorStatus | undefined>(undefined);
  protected readonly dirty = computed(() => draftChanged(this.connection(), this.draft()));

  constructor() {
    // Another connection on screen starts from its saved values.
    effect(() => {
      const connection = this.connection();
      this.draft.set(draftOf(connection));
      this.status.set(undefined);
    });
  }

  protected change(fields: Partial<ConnectionDraft>): void {
    this.draft.update((draft) => ({ ...draft, ...fields }));
    this.status.set(undefined);
  }

  protected async save(): Promise<void> {
    this.busy.set(true);
    try {
      const saved = await this.store.save(this.draft());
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
      await this.store.test(this.draft().id);
      this.status.set({ text: 'Connected', tone: 'passed' });
    } catch (error) {
      this.status.set({ text: readFailure(error).message, tone: 'failed' });
    } finally {
      this.busy.set(false);
    }
  }

  protected async remove(): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: 'Delete the connection?',
      message: 'Agents can no longer ask for it, and what you allowed them is forgotten.',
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
