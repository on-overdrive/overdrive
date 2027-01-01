import { Component, inject, input } from '@angular/core';
import { type TokenSavings } from '@backend/features/tasks';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TokenSavingsStore } from '../token-savings-store';

/** Shares of the context at which agents compact; zero keeps their own. */
const AUTO_COMPACT_PERCENTAGES: SegmentOption<string>[] = [
  { value: '0', label: 'Default' },
  { value: '50', label: '50%' },
  { value: '60', label: '60%' },
  { value: '70', label: '70%' },
  { value: '80', label: '80%' },
  { value: '90', label: '90%' },
];

/** Shares of a usage limit at which automatic work waits; zero never waits. */
const PAUSE_PERCENTAGES: SegmentOption<string>[] = [
  { value: '0', label: 'Never' },
  { value: '75', label: '75%' },
  { value: '85', label: '85%' },
  { value: '95', label: '95%' },
];

/** How running agents spend their tokens, and when automatic work waits. */
@Component({
  selector: 'app-token-savings-agent-card',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './token-savings-agent-card.html',
  styleUrls: ['../settings-card.css'],
  styles: `
    :host {
      display: block;
    }
  `,
})
export class TokenSavingsAgentCard {
  readonly savings = input.required<TokenSavings>();
  protected readonly store = inject(TokenSavingsStore);
  protected readonly percentages = AUTO_COMPACT_PERCENTAGES;
  protected readonly pausePercentages = PAUSE_PERCENTAGES;
}
