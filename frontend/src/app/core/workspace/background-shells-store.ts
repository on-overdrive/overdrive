import { Injectable, signal } from '@angular/core';
import type { BackgroundShell, BackgroundShellsChangedEvent } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** An agent's commands running in the background, with its task. */
interface AgentShells {
  taskId: string;
  shells: BackgroundShell[];
}

/** The commands the agents run in the background, read from their transcripts. */
@Injectable({ providedIn: 'root' })
export class BackgroundShellsStore {
  /** The agents running background commands, by terminal; the others are left out. */
  private readonly byTerminal = signal<Record<string, AgentShells>>({});

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<BackgroundShellsChangedEvent>('background-shells:changed', (event) =>
      this.byTerminal.update((current) => withShells(current, event)),
    );
    void ConversationsService.BackgroundShells().then((events) =>
      this.byTerminal.update((current) =>
        (events ?? []).reduce(
          (known, event) => (event.terminalId in current ? known : withShells(known, event)),
          current,
        ),
      ),
    );
  }

  /** The background commands of the agent of a terminal. */
  ofTerminal(terminalId: string): BackgroundShell[] {
    return this.byTerminal()[terminalId]?.shells ?? [];
  }

  /** The background commands of every agent of a task. */
  ofTask(taskId: string): BackgroundShell[] {
    return Object.values(this.byTerminal())
      .filter((agent) => agent.taskId === taskId)
      .flatMap((agent) => agent.shells);
  }
}

function withShells(
  current: Record<string, AgentShells>,
  event: BackgroundShellsChangedEvent,
): Record<string, AgentShells> {
  const next = { ...current };
  if (event.shells?.length) {
    next[event.terminalId] = { taskId: event.taskId, shells: event.shells };
  } else {
    delete next[event.terminalId];
  }
  return next;
}
