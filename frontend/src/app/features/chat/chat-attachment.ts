import { effect, inject } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ChatPreferenceStore } from './chat-preference-store';
import type { ChatRequests } from './chat-requests';

/** How often the chat tells again that it shows the agent, should the backend have missed it. */
const ATTACH_INTERVAL_MILLISECONDS = 15_000;

/**
 * Tells the backend that a chat shows the agent, so that the agent's
 * questions wait for an answer there, even while the window is hidden and its
 * timers are stopped; and keeps the requests of the agent read. Call it in an
 * injection context.
 */
export function keepChatAttached(
  taskId: () => string,
  terminalId: () => string,
  requests: ChatRequests,
): void {
  const preferences = inject(ChatPreferenceStore);
  effect((onCleanup) => {
    const [task, terminal] = [taskId(), terminalId()];
    if (!inDesktopHost()) {
      return;
    }
    const attach = (): void => {
      void ConversationsService.AttachChat(task, terminal).catch(() => undefined);
    };
    attach();
    void requests.load();
    const heartbeat = setInterval(attach, ATTACH_INTERVAL_MILLISECONDS);
    const stopListening = onRuntimeEvent<{ terminalId: string }>(
      'conversation:requests-changed',
      (event) => {
        if (event.terminalId === terminal) {
          void requests.load();
        }
      },
    );
    onCleanup(() => {
      clearInterval(heartbeat);
      stopListening();
      // Hidden with its task, the chat still takes the agent's questions;
      // only switching the pane to its terminal hands them to it.
      if (
        !preferences.enabled() ||
        !preferences.supports(terminal) ||
        preferences.showsTerminal(terminal)
      ) {
        void ConversationsService.DetachChat(task, terminal).catch(() => undefined);
      }
      requests.clear();
    });
  });
}
