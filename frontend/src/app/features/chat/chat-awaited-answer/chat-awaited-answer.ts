import { Component, input, output } from '@angular/core';
import type {
  Answer,
  Request as AgentRequest,
  TerminalMenu,
} from '@backend/features/conversations';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatPicker } from '../chat-picker/chat-picker';
import type { Picker } from '../chat-pickers';
import { ChatRequest } from '../chat-request/chat-request';

/** A request of the agent and the answer the user gave it. */
export interface AnsweredRequest {
  request: AgentRequest;
  answer: Answer;
}

/**
 * What the chat waits on the user for, above the message field: a picker of
 * /resume or /rewind, a menu of the agent's terminal, its questions and
 * permission requests, or a question only its terminal shows.
 */
@Component({
  selector: 'app-chat-awaited-answer',
  imports: [Icon, TranslatePipe, ChatPicker, ChatRequest],
  templateUrl: './chat-awaited-answer.html',
  styleUrl: './chat-awaited-answer.css',
})
export class ChatAwaitedAnswer {
  readonly picker = input<Picker>();
  readonly terminalMenu = input<TerminalMenu>();
  readonly requests = input<readonly AgentRequest[]>([]);
  /** The agent waits on something only its terminal shows. */
  readonly waitingInTerminal = input(false);
  readonly pickerClosed = output();
  readonly terminalMenuAnswered = output<number>();
  readonly answered = output<AnsweredRequest>();
  readonly released = output<AgentRequest>();
  /** Asks to show the terminal, where the agent waits for an answer. */
  readonly terminalRequested = output();
}
