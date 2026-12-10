import { Component, inject, input } from '@angular/core';
import { type TokenSavings } from '@backend/features/tasks';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TokenSavingsStore } from './token-savings-store';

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
  template: `
    <h3 class="card-title">{{ 'Running agents' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Compact automatically at' | t }}</span>
          <span class="row-hint">{{
            'The agent sums the conversation up once its context fills this much. Earlier keeps each message cheaper but forgets details sooner. Claude Code is told at launch; Overdrive asks Codex at the end of a turn. OpenCode and Pi keep their own setting.'
              | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="percentages"
          [value]="'' + savings().autoCompactPercentage"
          (valueChange)="store.change({ autoCompactPercentage: +$event })"
        />
      </div>
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Leave out the Overdrive tools' | t }}</span>
          <span class="row-hint">{{
            'Every message carries the definitions of the MCP tools of an agent. Without them, agents still reach the SSH connections through the Overdrive command line.'
              | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="savings().leaveOutOverdriveTools"
          (change)="store.change({ leaveOutOverdriveTools: $any($event.target).checked })"
        />
      </label>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Pause automatic work at' | t }}</span>
          <span class="row-hint">{{
            'Scheduled tasks and the babysitter wait while the 5-hour or 7-day usage of Claude is this high, then go on. Only the limits of Claude are known.'
              | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="pausePercentages"
          [value]="'' + savings().pauseAutomaticWorkAtPercentage"
          (valueChange)="store.change({ pauseAutomaticWorkAtPercentage: +$event })"
        />
      </div>
    </div>
  `,
  styleUrls: ['./settings-card.css'],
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
