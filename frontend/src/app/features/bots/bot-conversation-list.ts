import { Component, computed, inject, input, output } from '@angular/core';
import type { Bot, Conversation } from '@backend/features/bots';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { faceOf } from '@shared/bot-avatar-parts';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ResizeHandle } from '@shared/resize-handle';
import { BotConversationItem } from './bot-conversation-item';
import { conversationDays } from './conversation-days';

/** The conversations with a bot, by day, in its color. */
@Component({
  selector: 'app-bot-conversation-list',
  imports: [BotConversationItem, Icon, ResizeHandle, TranslatePipe],
  host: {
    role: 'navigation',
    '[attr.aria-label]': "i18n.t('Conversations')",
    '[style.--bot-color]': 'color()',
  },
  template: `
    <button type="button" class="new" [disabled]="starting()" (click)="started.emit()">
      <span class="plus"><app-icon name="plus" [size]="12" /></span>
      {{ 'New conversation' | t }}
    </button>
    <div class="days">
      @for (day of days(); track day.label) {
        <section>
          <h2>{{ day.label | t }}</h2>
          @for (conversation of day.conversations; track conversation.terminalId) {
            <app-bot-conversation-item
              [bot]="bot()"
              [conversation]="conversation"
              [status]="statuses.statusOf(conversation.terminalId)"
              [selected]="selectedTerminalId() === conversation.terminalId"
              (picked)="picked.emit(conversation)"
              (renamed)="renamed.emit({ conversation, title: $event })"
              (removed)="removed.emit(conversation)"
            />
          }
        </section>
      }
    </div>
    <app-resize-handle
      [label]="'Resize the list of conversations' | t"
      (moved)="resize($event)"
      (reset)="panels.resetBotConversations()"
    />
  `,
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      border-inline-end: 1px solid var(--color-border);
      background: color-mix(in srgb, var(--bot-color) 5%, var(--color-surface));
    }
    app-resize-handle {
      inset-inline-end: -5px;
    }
    .new {
      display: flex;
      flex: none;
      align-items: center;
      gap: var(--space-4);
      margin: var(--space-4) var(--space-4) var(--space-3);
      padding: var(--space-4);
      border: 1px solid color-mix(in srgb, var(--bot-color) 70%, var(--color-border));
      border-radius: var(--radius-lg);
      background: color-mix(in srgb, var(--bot-color) 22%, var(--color-surface));
      color: var(--color-text-strong);
      font: inherit;
      font-weight: 600;
      cursor: pointer;
    }
    .new:hover:not(:disabled) {
      background: color-mix(in srgb, var(--bot-color) 36%, var(--color-surface));
    }
    .new:disabled {
      opacity: 0.6;
      cursor: default;
    }
    .plus {
      display: grid;
      place-items: center;
      width: 22px;
      height: 22px;
      border-radius: 50%;
      background: var(--bot-color);
      color: #111418;
    }
    .days {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-5);
      min-height: 0;
      padding: var(--space-3) var(--space-4) var(--space-5);
      overflow-y: auto;
    }
    section {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    h2 {
      margin: 0;
      padding: 0 var(--space-4) var(--space-1);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
    }
  `,
})
export class BotConversationList {
  readonly bot = input.required<Bot>();
  readonly conversations = input.required<Conversation[]>();
  readonly selectedTerminalId = input('');
  readonly starting = input(false);
  readonly started = output<void>();
  readonly picked = output<Conversation>();
  readonly renamed = output<{ conversation: Conversation; title: string }>();
  readonly removed = output<Conversation>();

  protected readonly panels = inject(PanelsStore);
  protected readonly statuses = inject(AgentStatusesStore);
  protected readonly i18n = inject(I18nStore);
  protected readonly days = computed(() => conversationDays(this.conversations()));
  protected readonly color = computed(() => faceOf(this.bot().avatar, this.bot().name).color);

  /** The edge is on the left when the language reads from right to left. */
  protected resize(delta: number): void {
    const rightToLeft = document.documentElement.dir === 'rtl';
    this.panels.resizeBotConversations(rightToLeft ? -delta : delta);
  }
}
