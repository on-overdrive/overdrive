import { Component, computed, inject, input } from '@angular/core';
import { PromptCacheStore } from '@core/workspace/prompt-cache-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { PromptCacheBadge } from '@shared/prompt-cache-badge/prompt-cache-badge';

const MINUTE = 60_000;

/**
 * The prompt cache that lasts longest among the agents of a task, shown on
 * its worktree in the sidebar, with every warm agent in its tooltip.
 */
@Component({
  selector: 'app-prompt-cache-indicator',
  imports: [PromptCacheBadge],
  template: `
    @if (cache(); as cache) {
      <app-prompt-cache-badge
        [expiresAt]="cache.longest.expiresAt"
        [lifetimeMinutes]="cache.longest.lifetimeMinutes"
        [now]="store.now()"
        [title]="tooltip()"
        [compact]="true"
      />
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
    }
  `,
})
export class PromptCacheIndicator {
  readonly taskId = input.required<string>();
  protected readonly store = inject(PromptCacheStore);
  private readonly i18n = inject(I18nStore);

  protected readonly cache = computed(() => this.store.ofTask(this.taskId()));

  /** One line per warm agent: its task, the minutes left and whether it still runs. */
  protected readonly tooltip = computed(() => {
    const cache = this.cache();
    if (!cache) {
      return '';
    }
    const lines = cache.agents.map((agent) => {
      const minutes = Math.max(0, Math.floor((agent.expiresAt - this.store.now()) / MINUTE));
      return this.i18n.t(
        agent.running
          ? '{task}: {minutes} min left'
          : '{task}: {minutes} min left, ended — resume it to reuse the cache',
        {
          task: agent.taskTitle,
          minutes,
        },
      );
    });
    return [this.i18n.t('Warm Claude Code prompt caches'), ...lines].join('\n');
  });
}
