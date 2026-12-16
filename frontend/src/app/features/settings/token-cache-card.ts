import { Component, computed, inject, input } from '@angular/core';
import type { TokenHistory } from '@backend/features/usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { cacheEfficiencyOf } from './token-cache';
import { compactTokens, dollars } from './token-format';
import { sharesOf } from './token-history';

/** Why a conversation was sent again, by the cause the backend gives. */
const CAUSES: Record<string, { label: string; hint: string }> = {
  expired: {
    label: 'Cache expired',
    hint: 'The conversation went on after a pause longer than the life of its cache.',
  },
  modelChange: {
    label: 'Model changed',
    hint: 'Each model has its own cache: changing in the middle of a conversation sends it all again.',
  },
  other: {
    label: 'Other causes',
    hint: 'Something at the start of the conversation changed, such as its tools or instructions.',
  },
};

/** How much the prompt cache saved, and what sending conversations again cost. */
@Component({
  selector: 'app-token-cache-card',
  imports: [TranslatePipe],
  template: `
    <h3 class="card-title">{{ 'Prompt cache' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Read from the cache' | t }}</span>
          <span class="row-hint">{{
            'The share of the tokens sent to Claude that its cache already held, at a fraction of the price.'
              | t
          }}</span>
        </span>
        <span class="value">{{ share() }}</span>
      </div>
      @for (rebuild of rebuilds(); track rebuild.key) {
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ rebuild.label | t }}</span>
            <span class="row-hint">{{ rebuild.hint | t }}</span>
          </span>
          <span class="numbers">
            <span class="value">{{ rebuild.cost }}</span>
            <span class="row-hint">{{
              '{tokens} tokens sent again, {count} times'
                | t: { tokens: rebuild.tokens, count: rebuild.count }
            }}</span>
          </span>
        </div>
      }
    </div>
    @if (rebuilds().length > 0) {
      <p class="note">
        {{
          'The amounts are what sending the conversations again cost more than reading them from the cache, at the API prices. Settings > Token savings can warn before resuming one.'
            | t
        }}
      </p>
    }
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }
    .numbers {
      display: flex;
      flex-direction: column;
      align-items: flex-end;
      gap: var(--space-1);
    }
    .value {
      color: var(--color-text-strong);
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
    .note {
      margin: var(--space-3) 0 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class TokenCacheCard {
  private readonly i18n = inject(I18nStore);
  readonly history = input.required<TokenHistory>();
  /** The first day counted, as 2006-01-02; every day when empty. */
  readonly since = input.required<string>();

  protected readonly share = computed(() =>
    new Intl.NumberFormat(this.i18n.language(), {
      style: 'percent',
      maximumFractionDigits: 1,
    }).format(cacheEfficiencyOf(this.history().days ?? [], this.since()).share),
  );

  protected readonly rebuilds = computed(() => {
    const language = this.i18n.language();
    return sharesOf(this.history().cacheRebuilds ?? [], this.since()).map((rebuild) => ({
      key: rebuild.key,
      ...(CAUSES[rebuild.key] ?? CAUSES['other']),
      tokens: compactTokens(language, rebuild.total),
      cost: dollars(language, rebuild.apiCost),
      count: rebuild.calls,
    }));
  });
}
