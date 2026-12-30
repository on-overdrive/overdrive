import { Component, computed, input, output } from '@angular/core';
import type {
  Answer,
  Request as AgentRequest,
  TerminalMenu,
} from '@backend/features/conversations';
import type { Decision, Exit } from '@backend/features/sandboxexits';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SandboxExitCard } from '@shared/sandbox-exit-card/sandbox-exit-card';
import { TerminalPermission } from '@shared/terminal-permission/terminal-permission';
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
 * permission requests, whether it trusts its folder, or a question only its
 * terminal shows. An agent without a terminal on screen, such as a bot, is
 * answered here or interrupted.
 */
@Component({
  selector: 'app-chat-awaited-answer',
  imports: [Icon, TranslatePipe, ChatPicker, ChatRequest, SandboxExitCard, TerminalPermission],
  templateUrl: './chat-awaited-answer.html',
  styleUrl: './chat-awaited-answer.css',
})
export class ChatAwaitedAnswer {
  readonly picker = input<Picker>();
  readonly terminalMenu = input<TerminalMenu>();
  readonly requests = input<readonly AgentRequest[]>([]);
  /** The commands the agent asks to run outside its sandbox. */
  readonly sandboxExits = input<readonly Exit[]>([]);
  /** Whether the user can open the terminal of the agent. */
  readonly hasTerminal = input(true);
  /** The agent asks whether to trust its folder. */
  readonly asksForTrust = input(false);
  /** The agent waits on something only its terminal shows. */
  readonly waitingInTerminal = input(false);
  readonly pickerClosed = output();
  readonly terminalMenuAnswered = output<number>();
  readonly answered = output<AnsweredRequest>();
  readonly released = output<AgentRequest>();
  readonly sandboxExitDecided = output<{ exitId: string; decision: Decision }>();
  /** Asks to show the terminal, where the agent waits for an answer. */
  readonly terminalRequested = output();
  /** The user trusts the folder of the agent. */
  readonly trusted = output();
  /** Gives up the question of an agent whose terminal cannot be opened. */
  readonly interrupted = output();

  protected readonly question = computed(() =>
    this.hasTerminal()
      ? 'The agent is asking you something in its terminal'
      : 'The agent is asking you something',
  );

  /** Leaves the question to the terminal, or gives it up without one. */
  protected leave(): void {
    (this.hasTerminal() ? this.terminalRequested : this.interrupted).emit();
  }
}
