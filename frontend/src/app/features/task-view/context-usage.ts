import { Component, computed, inject, input } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { UsageStore } from '@core/workspace/usage-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { CompactionStore } from '@features/chat/compaction-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { UsageMeter } from '@shared/usage-meter';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const TOKENS_PER_THOUSAND = 1000;
const COMPACT_COMMAND = '/compact';
const CLEAR_COMMAND = '/clear';

/**
 * How much of its context window the agent of a task uses; a click compacts
 * or clears it. In the tab bar it follows the focused pane, unless the chat of that
 * pane carries its own meter; in a chat it shows the agent of its pane.
 */
@Component({
  selector: 'app-context-usage',
  imports: [TranslatePipe, UsageMeter],
  template: `
    @if (usage(); as usage) {
      @if (usage.contextUsedPercentage !== null && usage.contextUsedPercentage !== undefined) {
        <button type="button" [title]="detail()" (click)="compact()">
          <app-usage-meter
            [label]="'Context' | t"
            [percentage]="usage.contextUsedPercentage"
            [detail]="detail()"
          />
        </button>
      }
    }
  `,
  styles: `
    button {
      display: flex;
      padding: var(--space-1) var(--space-2);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      cursor: pointer;
    }
    button:hover {
      background: var(--color-hover);
    }
  `,
})
export class ContextUsage {
  readonly taskId = input.required<string>();
  /** The pane of the agent; empty follows the focused pane. */
  readonly paneId = input('');
  private readonly usageStore = inject(UsageStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly chat = inject(ChatPreferenceStore);
  private readonly compactions = inject(CompactionStore);
  /** The agent of the pane, the focused one, or the one of the task that reported last. */
  protected readonly usage = computed(() => {
    const paneId = this.paneId() || (this.layouts.focusedPane()[this.taskId()] ?? '');
    if (!this.paneId() && paneId && this.chat.showsChat(paneId)) {
      return undefined;
    }
    return this.usageStore.forAgent(this.taskId(), paneId);
  });
  protected readonly detail = computed(() => {
    const usage = this.usage();
    if (!usage) {
      return '';
    }
    const used = Math.round(usage.contextTokens / TOKENS_PER_THOUSAND);
    const size = Math.round(usage.autoCompactWindowSize / TOKENS_PER_THOUSAND);
    // The share is measured against the auto-compact window, found once the
    // context is full enough; the window of the model would mislead.
    const tokens = size
      ? this.i18n.t('{used}k of {size}k tokens before compacting', { used, size })
      : this.i18n.t('{used}k tokens', { used });
    const model = usage.model ? ` · ${usage.model}` : '';
    return `${tokens}${model} · ${this.i18n.t('Click to compact or clear the conversation')}`;
  });

  /**
   * Asks the agent to sum its conversation up, or to start it over, to free
   * its context.
   */
  protected async compact(): Promise<void> {
    const usage = this.usage();
    if (!usage?.agentId) {
      return;
    }
    const choice = await this.confirmations.choose({
      title: this.i18n.t('Free the context?'),
      message: this.i18n.t(
        'Compacting replaces the conversation with a summary; details of the earlier exchanges may be lost. Clearing starts the conversation over.',
      ),
      confirmLabel: 'Compact',
      alternativeLabel: 'Clear',
      tone: 'primary',
    });
    if (choice === 'cancelled') {
      return;
    }
    const compacting = choice === 'confirmed';
    if (compacting) {
      this.compactions.start(usage.agentId);
    }
    try {
      await ConversationsService.Send(
        usage.taskId,
        usage.agentId,
        compacting ? COMPACT_COMMAND : CLEAR_COMMAND,
      );
    } catch (error) {
      if (compacting) {
        this.compactions.finish(usage.agentId);
      }
      this.toasts.showFailure(error);
    }
  }
}
