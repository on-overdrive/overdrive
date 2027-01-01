import { Injectable, signal } from '@angular/core';
import type { Exchange } from '@backend/features/workflows';

const STORAGE_KEY = 'overdrive.factory-conversations';
/** How many exchanges of a workflow are kept once the application closes. */
const KEPT_EXCHANGES = 50;

/** A request about a workflow, the answer, and what became of the change if any. */
export interface WorkflowExchange extends Exchange {
  /** Dropped: undone or discarded, so that the agent no longer hears of it. */
  outcome: 'answered' | 'proposed' | 'changed' | 'dropped';
}

type Conversations = Readonly<Record<string, readonly WorkflowExchange[]>>;

/** What the user and the agent said of each workflow, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class WorkflowConversations {
  private readonly conversations = signal<Conversations>(readConversations());

  of(workflowId: string): readonly WorkflowExchange[] {
    return this.conversations()[workflowId] ?? [];
  }

  add(workflowId: string, exchange: WorkflowExchange): void {
    this.keep(workflowId, [...this.of(workflowId), exchange]);
  }

  /** Tells what became of the changes proposed or made from an exchange on. */
  settle(workflowId: string, from: number, outcome: 'changed' | 'dropped'): void {
    this.keep(
      workflowId,
      this.of(workflowId).map((exchange, index) =>
        index >= from && (outcome === 'dropped' || exchange.outcome === 'proposed')
          ? { ...exchange, outcome }
          : exchange,
      ),
    );
  }

  clear(workflowId: string): void {
    this.keep(workflowId, []);
  }

  private keep(workflowId: string, exchanges: readonly WorkflowExchange[]): void {
    this.conversations.update((conversations) => ({ ...conversations, [workflowId]: exchanges }));
    const kept = Object.entries(this.conversations())
      .filter(([, said]) => said.length > 0)
      .map(([id, said]) => [id, said.slice(-KEPT_EXCHANGES)]);
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(Object.fromEntries(kept)));
    } catch {
      // Without storage, the conversations last until the window closes.
    }
  }
}

function readConversations(): Conversations {
  try {
    const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as Conversations;
    return Object.fromEntries(
      Object.entries(stored).map(([workflowId, exchanges]) => {
        // The change proposed is gone with the window, and what was said of it with it.
        const proposed = exchanges.findIndex(({ outcome }) => outcome === 'proposed');
        return [
          workflowId,
          exchanges.map((exchange, index) =>
            proposed >= 0 && index >= proposed
              ? { ...exchange, outcome: 'dropped' as const }
              : exchange,
          ),
        ];
      }),
    );
  } catch {
    return {};
  }
}
