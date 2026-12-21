import { Component, inject, output, signal } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ParsedSSHCommand } from '../ssh-command';
import { destinationOf, suggestConnections } from '../ssh-suggestions';

/**
 * Suggests the hosts the user already connects to, found in the history of
 * their shells, which is read only when they ask.
 */
@Component({
  selector: 'app-ssh-suggestion-list',
  imports: [TranslatePipe, Icon],
  host: { '[class.listed]': 'suggestions() !== undefined' },
  templateUrl: './ssh-suggestion-list.html',
  styleUrl: './ssh-suggestion-list.css',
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
