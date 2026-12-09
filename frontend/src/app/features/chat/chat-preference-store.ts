import { Injectable, signal } from '@angular/core';

const ENABLED_STORAGE_KEY = 'overdrive.experimental.chatView';

/**
 * The experimental chat view: whether agents show as a chat rather than a
 * terminal, kept on this computer, and the panes the user switched back to
 * their terminal for a moment.
 */
@Injectable({ providedIn: 'root' })
export class ChatPreferenceStore {
  readonly enabled = signal(readEnabled());
  private readonly terminalPanes = signal<ReadonlySet<string>>(new Set());
  /** Panes whose agent writes no transcript the chat can read. */
  private readonly unsupportedPanes = signal<ReadonlySet<string>>(new Set());
  /** Panes showing the chat now, whose meters the chat itself carries. */
  private readonly chatPanes = signal<ReadonlySet<string>>(new Set());

  /** Whether a pane shows the chat now. */
  showsChat(paneId: string): boolean {
    return this.chatPanes().has(paneId);
  }

  setShowsChat(paneId: string, chat: boolean): void {
    const panes = new Set(this.chatPanes());
    if (chat) {
      panes.add(paneId);
    } else {
      panes.delete(paneId);
    }
    this.chatPanes.set(panes);
  }

  setEnabled(enabled: boolean): void {
    this.enabled.set(enabled);
    try {
      localStorage.setItem(ENABLED_STORAGE_KEY, String(enabled));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }

  /** Whether a pane shows its terminal rather than the chat. */
  showsTerminal(paneId: string): boolean {
    return this.terminalPanes().has(paneId);
  }

  /** Whether the chat can show the agent of a pane, as far as it knows. */
  supports(paneId: string): boolean {
    return !this.unsupportedPanes().has(paneId);
  }

  /** Remembers that the agent of a pane cannot show as a chat, until it changes. */
  setSupported(paneId: string, supported: boolean): void {
    const panes = new Set(this.unsupportedPanes());
    if (supported) {
      panes.delete(paneId);
    } else {
      panes.add(paneId);
    }
    this.unsupportedPanes.set(panes);
  }

  setShowsTerminal(paneId: string, terminal: boolean): void {
    const panes = new Set(this.terminalPanes());
    if (terminal) {
      panes.add(paneId);
    } else {
      panes.delete(paneId);
    }
    this.terminalPanes.set(panes);
  }
}

function readEnabled(): boolean {
  try {
    return localStorage.getItem(ENABLED_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}
