import { Component, computed, inject, input } from '@angular/core';
import type { TokenHistory } from '@backend/features/usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { cacheEfficiencyOf } from '../token-cache';
import { compactTokens, dollars } from '@core/usage/token-format';
import { sharesOf } from '@core/usage/token-history';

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
  templateUrl: './token-cache-card.html',
  styleUrls: ['../settings-card.css', './token-cache-card.css'],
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
