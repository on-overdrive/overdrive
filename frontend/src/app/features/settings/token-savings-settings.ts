import { Component, inject } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TokenBudgetCard } from './token-budget-card';
import { TokenSavingsAgentCard } from './token-savings-agent-card';
import { TokenSavingsResumeCard } from './token-savings-resume-card';
import { TokenSavingsStore } from './token-savings-store';
import { TokenSavingsToolsCard } from './token-savings-tools-card';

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
  template: `
    @if (store.savings(); as savings) {
      <app-token-savings-resume-card [savings]="savings" />
      <app-token-savings-agent-card [savings]="savings" />
      <app-token-budget-card />
      @if (!savings.leaveOutOverdriveTools) {
        <app-token-savings-tools-card [savings]="savings" />
      }
      <p class="note">
        {{
          'Claude Code, Codex, OpenCode and Pi tell when a cache expires and how large a conversation is. For other agents, the cache counts as expired a few minutes after the agent ends, and the size is unknown.'
            | t
        }}
      </p>
    }
  `,
  styleUrls: ['./settings-section.css'],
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
