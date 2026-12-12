/** The shortcut as it is shown, the same as in Claude Code on every system. */
export const SEND_NOW_LABEL = 'Ctrl+X S';

/** The agent that can take its queue before its turn ends. */
export const SEND_NOW_PROVIDER = 'claude-code';

/** How long the second key may take after Control+X. */
const CHORD_MILLISECONDS = 1500;

/** What a key does to the shortcut: starts it, completes it, or nothing. */
export type SendNowStep = 'started' | 'completed' | 'none';

/**
 * Recognizes the shortcut that sends a message now: Control+Enter, or
 * Control+X then S, with Control still held or not, as in Claude Code.
 */
export class SendNowShortcut {
  private startedAt = Number.NEGATIVE_INFINITY;

  /** Reads a key. With a text selected, Control+X is left to cut it. */
  press(event: KeyboardEvent, hasSelection: boolean): SendNowStep {
    // Holding Control again for the second key is not a key of its own.
    if (event.key === 'Control') {
      return 'none';
    }
    const started = event.timeStamp - this.startedAt <= CHORD_MILLISECONDS;
    this.startedAt = Number.NEGATIVE_INFINITY;
    if (event.altKey || event.metaKey || event.shiftKey) {
      return 'none';
    }
    const key = event.key.toLowerCase();
    if ((event.ctrlKey && key === 'enter') || (started && key === 's')) {
      return 'completed';
    }
    if (event.ctrlKey && key === 'x' && !hasSelection) {
      this.startedAt = event.timeStamp;
      return 'started';
    }
    return 'none';
  }
}
