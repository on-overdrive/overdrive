import { Component, computed, inject, input, output, signal } from '@angular/core';
import type { Message } from '@backend/features/conversations';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatImage } from './chat-image';
import { ChatRelayedMessage } from './chat-relayed-message';
import { ChatToolCall } from './chat-tool-call';
import { MarkdownText } from './markdown-text';
import { extractPastedImages } from './pasted-images';
import { relayedMessage } from './relayed-message';
import { SEND_NOW_LABEL } from './send-now-shortcut';

/** A message of the chat: the user's bubble, the agent's answer or a notice. */
@Component({
  selector: 'app-chat-message',
  host: { '[attr.data-role]': 'message().role' },
  imports: [TranslatePipe, ChatImage, ChatRelayedMessage, ChatToolCall, MarkdownText],
  template: `
    @switch (message().role) {
      @case ('user') {
        @if (relayed(); as relayed) {
          <app-chat-relayed-message [message]="relayed" />
        } @else {
          @if (images().length > 0 || pasted().names.length > 0) {
            <div class="images">
              @for (reference of images(); track reference) {
                <app-chat-image
                  [taskId]="taskId()"
                  [terminalId]="terminalId()"
                  [reference]="reference"
                />
              }
              @for (name of pasted().names; track name) {
                <app-chat-image [reference]="name" [pasted]="true" />
              }
            </div>
          }
          @if (pasted().text) {
            <div class="bubble" [class.shell]="shell()">{{ pasted().text }}</div>
          }
        }
      }
      @case ('queued') {
        @if (pasted().names.length > 0) {
          <div class="images">
            @for (name of pasted().names; track name) {
              <app-chat-image [reference]="name" [pasted]="true" />
            }
          </div>
        }
        <div class="bubble queued" [class.shell]="shell()">{{ pasted().text }}</div>
        <span class="queued-label">
          {{ 'Queued: the agent reads it when it can' | t }}
          @if (hurriable()) {
            <button type="button" class="send-now" (click)="hurried.emit()">
              {{ 'Send now' | t }}<kbd>{{ sendNowKeys }}</kbd>
            </button>
          }
          @if (editable()) {
            <button type="button" class="send-now" (click)="edited.emit()">
              {{ 'Edit' | t }}<kbd>↑</kbd>
            </button>
          }
        </span>
      }
      @case ('sending') {
        @if (text().startsWith('/')) {
          <div class="notice sending"><span class="spinner"></span>{{ text() }}</div>
        } @else {
          @if (pasted().names.length > 0) {
            <div class="images">
              @for (name of pasted().names; track name) {
                <app-chat-image [reference]="name" [pasted]="true" />
              }
            </div>
          }
          @if (pasted().text) {
            <div class="bubble sending" [class.shell]="shell()">{{ pasted().text }}</div>
          }
          <span class="sending-label"><span class="spinner"></span>{{ 'Sending…' | t }}</span>
        }
      }
      @case ('running') {
        <div class="bubble shell">{{ text() }}</div>
        <span class="sending-label"><span class="spinner"></span>{{ 'Running…' | t }}</span>
      }
      @case ('notice') {
        <div class="notice">{{ text() | t }}</div>
      }
      @default {
        <div class="answer">
          @for (part of message().parts ?? []; track $index) {
            @switch (part.kind) {
              @case ('tool') {
                @if (part.tool && !simple() && !toolsHidden()) {
                  <app-chat-tool-call [tool]="part.tool" />
                }
              }
              @case ('thinking') {
                @if (!simple()) {
                  <button type="button" class="thinking" (click)="toggleThinking($index)">
                    {{ (thinkingOpen().has($index) ? 'Hide the reasoning' : 'Reasoning') | t }}
                  </button>
                  @if (thinkingOpen().has($index)) {
                    <app-markdown-text class="thought" [text]="part.text" />
                  }
                }
              }
              @default {
                <app-markdown-text [text]="part.text" />
              }
            }
          }
        </div>
      }
    }
    @if (sentAt(); as sentAt) {
      <time class="sent-at" [attr.datetime]="message().time">{{ sentAt }}</time>
    }
  `,
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
    }
    /* The date shows on hover, in the gap below the message, on its side. */
    .sent-at {
      position: absolute;
      top: 100%;
      left: 0;
      padding-top: 2px;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      white-space: nowrap;
      opacity: 0;
      pointer-events: none;
      transition: opacity 120ms ease;
    }
    :host(:hover) .sent-at {
      opacity: 1;
    }
    :host([data-role='user']) .sent-at,
    :host([data-role='queued']) .sent-at,
    :host([data-role='sending']) .sent-at {
      right: 0;
      left: auto;
    }
    /* The window turns selection off; the messages are there to be copied. */
    .bubble,
    .answer,
    .notice {
      user-select: text;
    }
    .bubble.queued {
      border: 1px dashed var(--color-border-strong);
      background: transparent;
      color: var(--color-text-muted);
    }
    .queued-label {
      align-self: flex-end;
      margin-top: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .send-now {
      margin-left: var(--space-2);
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font: inherit;
      cursor: pointer;
    }
    .send-now:hover {
      text-decoration: underline;
    }
    .send-now kbd {
      margin-left: var(--space-2);
      color: var(--color-text-subtle);
      font-family: var(--font-mono);
    }
    .bubble.sending {
      opacity: 0.65;
    }
    .sending-label,
    .notice.sending {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
    .sending-label {
      align-self: flex-end;
      margin-top: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .spinner {
      width: 10px;
      height: 10px;
      border: 1.5px solid var(--color-border-strong);
      border-top-color: var(--color-text-muted);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
    .images {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: var(--space-3);
      margin-bottom: var(--space-3);
    }
    .bubble {
      align-self: flex-end;
      max-width: 80%;
      padding: var(--space-4) var(--space-5);
      border-radius: var(--radius-lg) var(--radius-lg) var(--radius-sm) var(--radius-lg);
      background: var(--color-accent-soft);
      color: var(--color-text-strong);
      line-height: 1.5;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    /* A command run in the shell mode of the agent, as the composer shows it. */
    .bubble.shell {
      border: 1px solid var(--color-warning);
      background: color-mix(in srgb, var(--color-warning) 10%, transparent);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
    }
    .bubble.queued.shell {
      border-style: dashed;
    }
    .notice {
      align-self: center;
      color: var(--color-text-subtle);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
    .answer {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      color: var(--color-text);
    }
    .thinking {
      align-self: flex-start;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      font-style: italic;
      cursor: pointer;
    }
    .thinking:hover {
      color: var(--color-text-muted);
    }
    .thought {
      padding-left: var(--space-4);
      border-left: 2px solid var(--color-border);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
  `,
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
