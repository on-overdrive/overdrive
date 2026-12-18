import { Injectable, signal } from '@angular/core';

const ENABLED_STORAGE_KEY = 'overdrive.experimental.chatView';
const TOOLS_HIDDEN_STORAGE_KEY = 'overdrive.chat.toolsHidden';

/**
 * The experimental chat view: whether agents show as a chat rather than a
 * terminal, kept on this computer, and the panes the user switched back to
 * their terminal for a moment.
 */
@Injectable({ providedIn: 'root' })
export class ChatPreferenceStore {
  readonly enabled = signal(readFlag(ENABLED_STORAGE_KEY));
  /**
   * Whether the chat hides the tool calls of the agents, showing only what
   * they say and what they do now.
   */
  readonly toolsHidden = signal(readFlag(TOOLS_HIDDEN_STORAGE_KEY));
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
    writeFlag(ENABLED_STORAGE_KEY, enabled);
  }

  setToolsHidden(hidden: boolean): void {
    this.toolsHidden.set(hidden);
    writeFlag(TOOLS_HIDDEN_STORAGE_KEY, hidden);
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

function readFlag(key: string): boolean {
  try {
    return localStorage.getItem(key) === 'true';
  } catch {
    return false;
  }
}

function writeFlag(key: string, value: boolean): void {
  try {
    localStorage.setItem(key, String(value));
  } catch {
    // Without storage, the choice lasts until the window closes.
  }
}
