import { Component, computed, inject, input } from '@angular/core';
import { UsageStore } from '@core/workspace/usage-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { UsageMeter } from '@shared/usage-meter';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const TOKENS_PER_THOUSAND = 1000;

/** How much of its context window the agent of a task uses. */
@Component({
  selector: 'app-context-usage',
  imports: [TranslatePipe, UsageMeter],
  template: `
    @if (usage(); as usage) {
      @if (usage.contextUsedPercentage !== null && usage.contextUsedPercentage !== undefined) {
        <app-usage-meter
          [label]="'Context' | t"
          [percentage]="usage.contextUsedPercentage"
          [detail]="detail()"
        />
      }
    }
  `,
})
export class ContextUsage {
  readonly taskId = input.required<string>();
  private readonly usageStore = inject(UsageStore);
  private readonly layouts = inject(LayoutsStore);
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
    const size = Math.round(usage.contextWindowSize / TOKENS_PER_THOUSAND);
    return `${used}k of ${size}k tokens${usage.model ? ' · ' + usage.model : ''}`;
  });
}
