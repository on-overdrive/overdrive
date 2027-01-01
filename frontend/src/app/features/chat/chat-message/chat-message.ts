import { Component, computed, inject, input, output, signal } from '@angular/core';
import type { Message } from '@backend/features/conversations';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatImage } from '../chat-image/chat-image';
import { ChatRelayedMessage } from '../chat-relayed-message/chat-relayed-message';
import { ChatToolCall } from '../chat-tool-call/chat-tool-call';
import { MarkdownText } from '../markdown-text/markdown-text';
import { extractPastedImages } from '../pasted-images';
import { relayedMessage } from '../relayed-message';
import { SEND_NOW_LABEL } from '../send-now-shortcut';

/** A message of the chat: the user's bubble, the agent's answer or a notice. */
@Component({
  selector: 'app-chat-message',
  host: { '[attr.data-role]': 'message().role' },
  imports: [TranslatePipe, ChatImage, ChatRelayedMessage, ChatToolCall, MarkdownText],
  templateUrl: './chat-message.html',
  styleUrl: './chat-message.css',
})
export class ChatMessage {
  readonly taskId = input('');
  readonly terminalId = input('');
  readonly message = input.required<Message>();
  /** Only the words of the agent show, not its tools nor its reasoning. */
  readonly simple = input(false);
  /** The tool calls of the agent do not show. */
  readonly toolsHidden = input(false);
  /** Whether the agent can take a queued message before its turn ends. */
  readonly hurriable = input(false);
  /** Asks the agent to take the queued messages now. */
  readonly hurried = output();
  /** Whether the queued messages can come back to the field, to be edited. */
  readonly editable = input(false);
  /** Takes the queued messages back to the field. */
  readonly edited = output();
  protected readonly sendNowKeys = SEND_NOW_LABEL;
  private readonly i18n = inject(I18nStore);
  /** When the message was sent, as the language of the interface writes it. */
  protected readonly sentAt = computed(() =>
    sentAtLabel(this.message().time, this.i18n.language()),
  );
  protected readonly thinkingOpen = signal<ReadonlySet<number>>(new Set());
  protected readonly text = computed(() =>
    (this.message().parts ?? [])
      .filter((part) => part.kind !== 'image')
      .map((part) => part.text)
      .join('\n\n'),
  );
  /** The text of a user message without the paths of the images pasted in it. */
  protected readonly pasted = computed(() => extractPastedImages(this.text()));
  /** The message another agent, a bot or Overdrive sent, shown apart. */
  protected readonly relayed = computed(() => relayedMessage(this.text()));
  /** Whether the message is a command the agent ran in its shell mode. */
  protected readonly shell = computed(() => this.text().startsWith('!'));
  /** The references of the images of a user message. */
  protected readonly images = computed(() =>
    (this.message().parts ?? [])
      .filter((part) => part.kind === 'image')
      .map((part) => part.image ?? ''),
  );

  protected toggleThinking(index: number): void {
    const open = new Set(this.thinkingOpen());
    if (!open.delete(index)) {
      open.add(index);
    }
    this.thinkingOpen.set(open);
  }
}

/** A date and an hour, such as "16 Dec 2026, 14:32"; empty for an unknown date. */
export function sentAtLabel(time: string | undefined, language: string): string {
  const date = time ? new Date(time) : undefined;
  if (!date || Number.isNaN(date.getTime()) || date.getTime() <= 0) {
    return '';
  }
  return new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeStyle: 'short' }).format(
    date,
  );
}
