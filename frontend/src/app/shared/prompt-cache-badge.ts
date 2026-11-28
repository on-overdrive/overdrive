import { Component, computed, input } from '@angular/core';
import { Icon } from './icon';
import { TranslatePipe } from './i18n/translate-pipe';

const MINUTE = 60_000;
/** Below this share of its lifetime, the cache is about to go cold. */
const COOLING_SHARE = 0.2;
/** With more time left than this, there is nothing to watch yet. */
const HIDDEN_ABOVE = 55 * MINUTE;

/**
 * A flame with the minutes left before a prompt cache goes cold, out of sight
 * while more than 55 of them remain.
 */
@Component({
  selector: 'app-prompt-cache-badge',
  imports: [Icon, TranslatePipe],
  host: {
    '[class.cooling]': 'cooling()',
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
    :host(.cooling) .badge {
      background: var(--color-active);
      color: var(--color-text-muted);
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
  protected readonly cooling = computed(
    () => this.left() < this.lifetimeMinutes() * MINUTE * COOLING_SHARE,
  );
}
