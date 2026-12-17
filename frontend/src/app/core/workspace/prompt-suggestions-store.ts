import { Injectable, signal } from '@angular/core';

/** The next message each agent suggests in its terminal, for its chat to offer it. */
@Injectable({ providedIn: 'root' })
export class PromptSuggestionsStore {
  private readonly byTerminal = signal<Record<string, string>>({});

  ofTerminal(terminalId: string): string {
    return this.byTerminal()[terminalId] ?? '';
  }

  set(terminalId: string, suggestion: string): void {
    if (this.ofTerminal(terminalId) !== suggestion) {
      this.byTerminal.update((suggestions) => ({ ...suggestions, [terminalId]: suggestion }));
    }
  }
}
