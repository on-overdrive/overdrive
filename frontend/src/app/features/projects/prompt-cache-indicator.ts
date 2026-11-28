import { Component, computed, inject, input } from '@angular/core';
import { PromptCacheStore } from '@core/workspace/prompt-cache-store';
import { remainingLabel } from '@core/workspace/prompt-caches';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';

const ONE_WORKSPACE =
  'Warm prompt cache ({lifetime} min) in 1 workspace: resuming its agent before it goes cold costs less.';
const SEVERAL_WORKSPACES =
  'Warm prompt cache ({lifetime} min) in {count} workspaces: resuming an agent before it goes cold costs less.';

/** Below this share of its lifetime, the cache is about to go cold. */
const COOLING_SHARE = 0.2;

/** A flame with the minutes left while a project has a warm prompt cache. */
@Component({
  selector: 'app-prompt-cache-indicator',
  imports: [TranslatePipe, Icon],
  template: `
    @if (cache(); as cache) {
      <span
        class="indicator"
        [class.cooling]="cache.cooling"
        [title]="
          (cache.workspaces === 1 ? ONE_WORKSPACE : SEVERAL_WORKSPACES)
            | t: { lifetime: cache.lifetimeMinutes, count: cache.workspaces }
        "
      >
        <app-icon name="fire" [size]="12" />
        {{ cache.remaining | t }}
      </span>
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
    }
    .indicator {
      display: inline-flex;
      align-items: center;
      gap: 2px;
      padding: 0 5px;
      border-radius: 999px;
      background: color-mix(in srgb, var(--color-warning) 14%, transparent);
      color: var(--color-warning);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 500;
      white-space: nowrap;
    }
    .cooling {
      background: var(--color-active);
      color: var(--color-text-muted);
    }
  `,
})
export class PromptCacheIndicator {
  readonly projectId = input.required<string>();
  private readonly store = inject(PromptCacheStore);
  protected readonly ONE_WORKSPACE = ONE_WORKSPACE;
  protected readonly SEVERAL_WORKSPACES = SEVERAL_WORKSPACES;

  protected readonly cache = computed(() => {
    const cache = this.store.of(this.projectId());
    if (!cache) {
      return null;
    }
    const left = cache.expiresAt - this.store.now();
    return {
      ...cache,
      remaining: remainingLabel(left),
      cooling: left < cache.lifetimeMinutes * 60_000 * COOLING_SHARE,
    };
  });
}
