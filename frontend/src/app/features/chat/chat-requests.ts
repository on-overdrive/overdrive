import { signal } from '@angular/core';
import {
  Service as ConversationsService,
  type Answer,
  type Request as AgentRequest,
} from '@backend/features/conversations';

/** The agent whose requests are read. */
export interface RequestSource {
  taskId: () => string;
  terminalId: () => string;
  failed: (error: unknown) => void;
}

/** The questions and permission requests the agent waits on in the chat. */
export class ChatRequests {
  readonly list = signal<AgentRequest[]>([]);

  constructor(private readonly source: RequestSource) {}

  async load(): Promise<void> {
    const terminalId = this.source.terminalId();
    try {
      const requests =
        (await ConversationsService.PendingRequests(this.source.taskId(), terminalId)) ?? [];
      if (terminalId === this.source.terminalId()) {
        this.list.set(requests);
      }
    } catch {
      // The requests show again at the next change.
    }
  }

  clear(): void {
    this.list.set([]);
  }

  /** Answers a request, and tells whether the agent took the answer. */
  async answer(request: AgentRequest, answer: Answer): Promise<boolean> {
    let answered = false;
    try {
      await ConversationsService.AnswerRequest(request.id, answer);
      answered = true;
    } catch (error) {
      this.source.failed(error);
    }
    await this.load();
    return answered;
  }

  /** Hands a request back to the terminal of the agent. */
  async release(request: AgentRequest): Promise<void> {
    await ConversationsService.ReleaseRequest(request.id);
    await this.load();
  }
}
