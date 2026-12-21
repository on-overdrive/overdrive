import { Component, inject } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TokenBudgetCard } from '../token-budget-card/token-budget-card';
import { TokenSavingsAgentCard } from '../token-savings-agent-card/token-savings-agent-card';
import { TokenSavingsResumeCard } from '../token-savings-resume-card/token-savings-resume-card';
import { TokenSavingsStore } from '../token-savings-store';
import { TokenSavingsToolsCard } from '../token-savings-tools-card/token-savings-tools-card';

/** Preferences that keep agents from spending tokens for nothing. */
@Component({
  selector: 'app-token-savings-settings',
  imports: [
    TranslatePipe,
    TokenSavingsResumeCard,
    TokenSavingsAgentCard,
    TokenBudgetCard,
    TokenSavingsToolsCard,
  ],
  templateUrl: './token-savings-settings.html',
  styleUrls: ['../settings-section.css'],
  styles: `
    .note {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class TokenSavingsSettings {
  protected readonly store = inject(TokenSavingsStore);

  constructor() {
    this.store.load();
  }
}
