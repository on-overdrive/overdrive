import { Injectable, signal } from '@angular/core';
import type { RemoteControlChangedEvent } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The command of Claude Code that switches its remote control on. */
const REMOTE_CONTROL_COMMAND = '/remote-control';

/** The agents that can be followed and driven from another device. */
@Injectable({ providedIn: 'root' })
export class RemoteControlStore {
  /** The page of each session under remote control, by terminal; empty once off. */
  private readonly pages = signal<Record<string, string>>({});

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<RemoteControlChangedEvent>('remote-control:changed', (event) =>
      this.pages.update((pages) => ({ ...pages, [event.terminalId]: event.url })),
    );
    void ConversationsService.RemoteControls().then((events) =>
      // An event received meanwhile is more recent.
      this.pages.update((pages) => ({
        ...Object.fromEntries((events ?? []).map((event) => [event.terminalId, event.url])),
        ...pages,
      })),
    );
  }

  /** The page of the session of a terminal, empty while its remote control is off. */
  pageOf(terminalId: string): string {
    return this.pages()[terminalId] ?? '';
  }

  /** Asks the agent of a terminal to switch its remote control on. */
  switchOn(taskId: string, terminalId: string): Promise<void> {
    return ConversationsService.Send(taskId, terminalId, REMOTE_CONTROL_COMMAND);
  }
}
