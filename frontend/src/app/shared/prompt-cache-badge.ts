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
 * while more than 55 of them remain. It turns from green to orange to red as
 * the cache expires.
 */
@Component({
  selector: 'app-prompt-cache-badge',
  imports: [Icon, TranslatePipe],
  host: {
    '[attr.data-stage]': 'stage()',
    '[style.display]': "hidden() ? 'none' : null",
    '[attr.title]': 'null',
  },
  template: `
    <span class="badge" [title]="title()">
      <app-icon name="fire" [size]="12" />
      {{ remaining() | t }}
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

  private readonly left = computed(() => this.expiresAt() - this.now());
  protected readonly hidden = computed(() => this.left() > HIDDEN_ABOVE);
  protected readonly remaining = computed(() =>
    this.left() < MINUTE ? '< 1 min' : `${Math.floor(this.left() / MINUTE)} min`,
  );
  protected readonly stage = computed(() => cacheStage(this.left(), this.lifetimeMinutes()));
}
