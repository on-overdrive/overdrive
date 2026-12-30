import { computed, inject, Injectable, signal } from '@angular/core';
import {
  Service as ConversationsService,
  type Answer,
  type AwaitedAnswer,
  type Request as AgentRequest,
} from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** What the agents wait on the user for, and the answers given from the factory. */
@Injectable({ providedIn: 'root' })
export class QuestionsStore {
  private readonly toasts = inject(ToastStore);
  private readonly awaited = signal<AwaitedAnswer[]>([]);
  /** The tasks an agent of which asks something. */
  readonly askingTaskIds = computed<ReadonlySet<string>>(
    () => new Set(this.awaited().map((answer) => answer.taskId)),
  );

  of(taskId: string): AwaitedAnswer[] {
    return this.awaited().filter((answer) => answer.taskId === taskId);
  }

  /** Has the agents of these tasks wait for an answer here, rather than ask in their terminal. */
  async watch(taskIds: string[]): Promise<void> {
    if (inDesktopHost()) {
      await ConversationsService.WatchTasks(taskIds).catch(() => undefined);
    }
  }

  async check(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.awaited.set((await ConversationsService.AwaitedAnswers()) ?? []);
    } catch {
      // The next check tells.
    }
  }

  answerRequest(request: AgentRequest, answer: Answer): Promise<void> {
    return this.settle(request.terminalId, () =>
      ConversationsService.AnswerRequest(request.id, answer),
    );
  }

  /** Hands a request back to the terminal of its agent. */
  releaseRequest(request: AgentRequest): Promise<void> {
    return this.settle(request.terminalId, () => ConversationsService.ReleaseRequest(request.id));
  }

  answerMenu(asked: AwaitedAnswer, option: number): Promise<void> {
    const question = asked.menu?.question ?? '';
    return this.settle(asked.terminalId, () =>
      ConversationsService.AnswerTerminalMenu(asked.taskId, asked.terminalId, question, option),
    );
  }

  trustFolder(asked: AwaitedAnswer): Promise<void> {
    return this.settle(asked.terminalId, () =>
      ConversationsService.TrustFolder(asked.taskId, asked.terminalId),
    );
  }

  /** Answers, with the question gone at once so that it is not answered twice. */
  private async settle(terminalId: string, answer: () => Promise<unknown>): Promise<void> {
    this.awaited.update((awaited) => awaited.filter((asked) => asked.terminalId !== terminalId));
    try {
      await answer();
    } catch (error) {
      this.toasts.showFailure(error);
      await this.check();
    }
  }
}
