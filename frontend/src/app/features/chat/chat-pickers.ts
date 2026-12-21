import { signal } from '@angular/core';
import { Service as ConversationsService, type Message } from '@backend/features/conversations';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeSince } from '@shared/time-since';
import type { PickerOption } from './chat-picker/chat-picker';
import { textOf } from './transcript-messages';

/** A choice the chat waits on, with what to do once made. */
export interface Picker {
  title: string;
  emptyText: string;
  options: PickerOption[];
  choose: (index: number) => void;
}

/** The chat the pickers belong to, and what they change in it. */
export interface PickerHost {
  taskId: () => string;
  terminalId: () => string;
  /** The messages of the conversation as the agent goes on with it. */
  currentMessages: () => readonly Message[];
  /** The messages a rewind took back, to hide. */
  rewound: (messageIds: readonly string[]) => void;
  /** Puts a message back in the field. */
  restore: (text: string) => void;
  /** Reads the transcript again, which changed. */
  refresh: () => void;
  failed: (error: unknown) => void;
}

/**
 * The choices /resume and /rewind open in the chat, in place of the menus
 * the agent shows in its terminal.
 */
export class ChatPickers {
  /** The choice shown, if any. */
  readonly shown = signal<Picker | undefined>(undefined);

  constructor(
    private readonly host: PickerHost,
    private readonly i18n: I18nStore,
  ) {}

  /** Opens the picker of /resume or /rewind sent alone, and tells whether it did. */
  open(text: string): boolean {
    if (text === '/resume') {
      void this.pickConversation();
    } else if (text === '/rewind') {
      this.pickMessage();
    }
    return text === '/resume' || text === '/rewind';
  }

  close(): void {
    this.shown.set(undefined);
  }

  private async pickConversation(): Promise<void> {
    try {
      const conversations =
        (await ConversationsService.PastConversations(
          this.host.taskId(),
          this.host.terminalId(),
        )) ?? [];
      const language = this.i18n.language();
      this.shown.set({
        title: 'Resume a conversation',
        emptyText: 'No other conversation to resume',
        options: conversations.map((conversation) => ({
          label: conversation.firstMessage || this.i18n.t('No message'),
          detail: timeSince(conversation.updatedAt, language),
        })),
        choose: (index) => void this.resumeConversation(conversations[index].sessionIdentifier),
      });
    } catch (error) {
      this.host.failed(error);
    }
  }

  private async resumeConversation(sessionIdentifier: string): Promise<void> {
    this.close();
    try {
      await ConversationsService.Send(
        this.host.taskId(),
        this.host.terminalId(),
        `/resume ${sessionIdentifier}`,
      );
      this.host.refresh();
    } catch (error) {
      this.host.failed(error);
    }
  }

  /** Offers the user's messages, the latest first, to go back to before one. */
  private pickMessage(): void {
    const sent = this.host
      .currentMessages()
      .filter((message) => message.role === 'user')
      .reverse();
    const language = this.i18n.language();
    this.shown.set({
      title: 'Go back to before a message',
      emptyText: 'No message to go back to',
      options: sent.map((message) => ({
        label: textOf(message),
        detail: message.time ? timeSince(message.time, language) : undefined,
      })),
      choose: (index) => this.pickRestore(index + 1, sent[index]),
    });
  }

  private pickRestore(messagesBack: number, message: Message): void {
    this.shown.set({
      title: 'What goes back?',
      emptyText: '',
      options: [
        { label: this.i18n.t('The conversation') },
        {
          label: this.i18n.t('The code and the conversation'),
          detail: this.i18n.t('The files the agent changed since go back too'),
        },
      ],
      choose: (index) => void this.rewind(messagesBack, index === 1, message),
    });
  }

  /** Goes back to before a message, which returns to the field to be sent again. */
  private async rewind(
    messagesBack: number,
    restoreCode: boolean,
    message: Message,
  ): Promise<void> {
    this.close();
    try {
      await ConversationsService.Rewind(
        this.host.taskId(),
        this.host.terminalId(),
        messagesBack,
        restoreCode,
      );
      const messages = this.host.currentMessages();
      const start = messages.findIndex((current) => current.id === message.id);
      this.host.rewound(start < 0 ? [] : messages.slice(start).map((taken) => taken.id));
      this.host.restore(textOf(message));
      this.host.refresh();
    } catch (error) {
      this.host.failed(error);
    }
  }
}
