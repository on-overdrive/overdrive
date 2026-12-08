import { Component, computed, input } from '@angular/core';
import { Icon } from './icon';
import { TranslatePipe } from './i18n/translate-pipe';

const MINUTE = 60_000;
/** Below this share of its lifetime, the cache is past its prime. */
const COOLING_SHARE = 0.5;
/** Below this share of its lifetime, the cache is about to go cold. */
const EXPIRING_SHARE = 0.2;
/** With more time left than this, there is nothing to watch yet. */
const HIDDEN_ABOVE = 55 * MINUTE;

/** How close a prompt cache is to going cold. */
export type CacheStage = 'fresh' | 'cooling' | 'expiring';

/** The stage of a cache, by the share of its lifetime it has left. */
export function cacheStage(millisecondsLeft: number, lifetimeMinutes: number): CacheStage {
  const share = millisecondsLeft / (lifetimeMinutes * MINUTE);
  if (share < EXPIRING_SHARE) {
    return 'expiring';
  }
  return share < COOLING_SHARE ? 'cooling' : 'fresh';
}

/**
 * A flame with the minutes left before a prompt cache goes cold, out of sight
 * while more than 55 of them remain; compact, it drops the pill and the unit. It turns from green to orange to red as
 * the cache expires.
 */
@Component({
  selector: 'app-prompt-cache-badge',
  imports: [Icon, TranslatePipe],
  host: {
    '[attr.data-stage]': 'stage()',
    '[style.display]': "hidden() ? 'none' : null",
    '[attr.title]': 'null',
    '[class.compact]': 'compact()',
  },
  template: `
    <span class="badge" [title]="title()">
      <app-icon name="fire" [size]="compact() ? 11 : 12" />
      {{ compact() ? shortRemaining() : (remaining() | t) }}
    </span>
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
    }
    .badge {
      --stage-color: var(--color-success);
      display: inline-flex;
      align-items: center;
      gap: 2px;
      padding: 0 5px;
      border-radius: 999px;
      background: color-mix(in srgb, var(--stage-color) 14%, transparent);
      color: var(--stage-color);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 500;
      line-height: 18px;
      white-space: nowrap;
    }
    /* In a list row: the flame and the minutes, without the pill. */
    :host(.compact) .badge {
      gap: 1px;
      padding: 0;
      background: none;
      font-size: 10px;
      line-height: 14px;
    }
    :host([data-stage='cooling']) .badge {
      --stage-color: var(--color-warning);
    }
    :host([data-stage='expiring']) .badge {
      --stage-color: var(--color-danger);
    }
  `,
})
export class PromptCacheBadge {
  readonly expiresAt = input.required<number>();
  readonly lifetimeMinutes = input.required<number>();
  readonly now = input.required<number>();
  readonly title = input('');
  /** Only the flame and the number of minutes, for the rows of a list. */
  readonly compact = input(false);

  private readonly left = computed(() => this.expiresAt() - this.now());
  protected readonly hidden = computed(() => this.left() > HIDDEN_ABOVE);
  protected readonly remaining = computed(() =>
    this.left() < MINUTE ? '< 1 min' : `${Math.floor(this.left() / MINUTE)} min`,
  );
  /** The minutes left, "<1" in the last one. */
  protected readonly shortRemaining = computed(() =>
    this.left() < MINUTE ? '<1' : `${Math.floor(this.left() / MINUTE)}`,
  );
  protected readonly stage = computed(() => cacheStage(this.left(), this.lifetimeMinutes()));
}
