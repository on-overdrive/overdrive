import { Component, inject, output, signal } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ParsedSSHCommand } from './ssh-command';
import { destinationOf, suggestConnections } from './ssh-suggestions';

/**
 * Suggests the hosts the user already connects to, found in the history of
 * their shells, which is read only when they ask.
 */
@Component({
  selector: 'app-ssh-suggestion-list',
  imports: [TranslatePipe, Icon],
  host: { '[class.listed]': 'suggestions() !== undefined' },
  template: `
    @if (suggestions(); as suggestions) {
      @for (suggestion of suggestions; track $index) {
        <button
          type="button"
          class="button small monospace"
          [title]="suggestion.identityFile"
          (click)="chosen.emit(suggestion)"
        >
          {{ destinationOf(suggestion) }}
        </button>
      } @empty {
        <p>{{ 'No other host in your shell history' | t }}</p>
      }
    } @else {
      <button type="button" class="button small ghost" [disabled]="searching()" (click)="search()">
        <app-icon name="search" [size]="12" /> {{ 'Suggest from my shell history' | t }}
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
    /* The hosts found take a line of their own, under the hint. */
    :host(.listed) {
      flex-basis: 100%;
    }
    .button {
      max-width: 100%;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    p {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class SSHSuggestionList {
  readonly chosen = output<ParsedSSHCommand>();
  private readonly store = inject(SSHConnectionsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly destinationOf = destinationOf;
  protected readonly searching = signal(false);
  /** Undefined until the user asks for them. */
  protected readonly suggestions = signal<ParsedSSHCommand[] | undefined>(undefined);

  protected async search(): Promise<void> {
    this.searching.set(true);
    try {
      const commands = await this.store.shellHistoryCommands();
      this.suggestions.set(suggestConnections(commands, this.store.connections()));
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.searching.set(false);
    }
  }
}
