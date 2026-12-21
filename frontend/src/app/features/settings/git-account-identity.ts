import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import type { CommitIdentity, GitAccount } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { readFailure } from '@core/runtime/failure';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { isSaveShortcut } from '@shared/save-shortcut';

const NO_IDENTITY: CommitIdentity = { name: '', email: '', sshKey: '' };

/**
 * Who the projects using an account commit as, and the SSH key they push
 * with. Overdrive writes them in the repositories of the projects that choose
 * the account.
 */
@Component({
  selector: 'app-git-account-identity',
  imports: [TranslatePipe],
  template: `
    <header>
      <span class="heading">
        <span class="title">{{ 'Commit identity' | t }}</span>
        <span class="summary">
          {{
            'Written in the git configuration of the projects that choose this account, for you and the agents.'
              | t
          }}
        </span>
      </span>
      <button type="button" class="button small" [disabled]="busy()" (click)="suggest()">
        {{ 'Fill from {service}' | t: { service: service() } }}
      </button>
    </header>
    <form (submit)="$event.preventDefault(); save()" (keydown)="saveOnShortcut($event)">
      <label class="field-row">
        <span class="field-label">{{ 'Name' | t }}</span>
        <input
          class="text-input"
          spellcheck="false"
          autocomplete="off"
          [value]="draft().name"
          (input)="change({ name: $any($event.target).value })"
        />
      </label>
      <label class="field-row">
        <span class="field-label">{{ 'Email' | t }}</span>
        <input
          class="text-input"
          type="email"
          spellcheck="false"
          autocomplete="off"
          [value]="draft().email"
          (input)="change({ email: $any($event.target).value })"
        />
      </label>
      <label class="field-row">
        <span class="field-label">{{ 'SSH key' | t }}</span>
        <span class="token">
          <input
            class="text-input monospace"
            spellcheck="false"
            autocomplete="off"
            [placeholder]="'Optional, your SSH configuration is used' | t"
            [value]="draft().sshKey"
            (input)="change({ sshKey: $any($event.target).value })"
          />
          <button type="button" class="button small ghost" (click)="chooseKey()">
            {{ 'Choose…' | t }}
          </button>
        </span>
      </label>
      <p class="permissions">
        {{
          'With two accounts on the same server, give each its key: SSH would otherwise push with the first key the server accepts.'
            | t
        }}
      </p>
      <div class="actions">
        @if (failure()) {
          <span class="failure">{{ failure() }}</span>
        }
        <button type="submit" class="button small primary" [disabled]="!dirty() || busy()">
          {{ (busy() ? 'Saving…' : 'Save') | t }}
        </button>
      </div>
    </form>
  `,
  styleUrl: './connection-card.css',
  styles: `
    .permissions {
      margin-block: 0;
    }
  `,
})
export class GitAccountIdentity {
  readonly account = input.required<GitAccount>();
  /** The name of the server, such as Gitea. */
  readonly service = input.required<string>();
  private readonly reviews = inject(ReviewsStore);
  private readonly sshConnections = inject(SSHConnectionsStore);

  protected readonly draft = signal<CommitIdentity>(NO_IDENTITY);
  protected readonly busy = signal(false);
  protected readonly failure = signal('');

  private readonly saved = computed(() => this.account().identity ?? NO_IDENTITY, {
    equal: (left, right) =>
      left.name === right.name && left.email === right.email && left.sshKey === right.sshKey,
  });
  protected readonly dirty = computed(() => {
    const draft = this.draft();
    const saved = this.saved();
    return (
      draft.name.trim() !== saved.name ||
      draft.email.trim() !== saved.email ||
      draft.sshKey.trim() !== saved.sshKey
    );
  });

  constructor() {
    effect(() => this.draft.set(this.saved()));
  }

  protected change(fields: Partial<CommitIdentity>): void {
    this.draft.update((draft) => ({ ...draft, ...fields }));
    this.failure.set('');
  }

  /** Fills the name and email the server gives, keeping the key. */
  protected async suggest(): Promise<void> {
    await this.during(async () => {
      const suggested = await this.reviews.suggestIdentity(this.account().id);
      this.change({
        name: suggested.name || this.draft().name,
        email: suggested.email || this.draft().email,
      });
    });
  }

  protected async chooseKey(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: 'SSH key',
      CanChooseFiles: true,
      CanChooseDirectories: false,
      ShowHiddenFiles: true,
      Directory: await this.sshConnections.keysDirectory(),
      ButtonText: 'Choose',
    });
    if (path && !Array.isArray(path)) {
      this.change({ sshKey: path });
    }
  }

  protected async save(): Promise<void> {
    if (!this.dirty() || this.busy()) {
      return;
    }
    const { name, email, sshKey } = this.draft();
    await this.during(() =>
      this.reviews.saveAccountIdentity(this.account().id, {
        name: name.trim(),
        email: email.trim(),
        sshKey: sshKey.trim(),
      }),
    );
  }

  protected saveOnShortcut(event: KeyboardEvent): void {
    if (isSaveShortcut(event)) {
      event.preventDefault();
      void this.save();
    }
  }

  private async during(action: () => Promise<void>): Promise<void> {
    this.busy.set(true);
    this.failure.set('');
    try {
      await action();
    } catch (error) {
      this.failure.set(readFailure(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}
