import { Component, computed, inject, input } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { UsageStore } from '@core/workspace/usage-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { UsageMeter } from '@shared/usage-meter';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const TOKENS_PER_THOUSAND = 1000;
const COMPACT_COMMAND = '/compact';

/** How much of its context window the agent of a task uses; a click compacts it. */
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
  private readonly usageStore = inject(UsageStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  /** The focused agent, or the agent of the task that reported last. */
  protected readonly usage = computed(() =>
    this.usageStore.forAgent(this.taskId(), this.layouts.focusedPane()[this.taskId()] ?? ''),
  );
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
    return `${tokens}${model} · ${this.i18n.t('Click to compact the conversation')}`;
  });

  /** Asks the agent to sum its conversation up, to free its context. */
  protected async compact(): Promise<void> {
    const usage = this.usage();
    if (!usage?.agentId) {
      return;
    }
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Compact the conversation?'),
      message: this.i18n.t(
        'The agent replaces its conversation with a summary, which frees its context. Details of the earlier exchanges may be lost.',
      ),
      confirmLabel: 'Compact',
      tone: 'primary',
    });
    if (!confirmed) {
      return;
    }
    try {
      await ConversationsService.Send(usage.taskId, usage.agentId, COMPACT_COMMAND);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
