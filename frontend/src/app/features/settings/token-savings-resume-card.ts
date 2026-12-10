import { Component, inject, input } from '@angular/core';
import { ResumePolicy, type TokenSavings } from '@backend/features/tasks';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TokenSavingsStore } from './token-savings-store';

const RESUME_POLICIES: SegmentOption<ResumePolicy>[] = [
  { value: ResumePolicy.ResumePolicyAllow, label: 'Resume' },
  { value: ResumePolicy.ResumePolicyWarn, label: 'Ask first' },
  { value: ResumePolicy.ResumePolicyStartFresh, label: 'New session' },
];

/** Sizes of context, in tokens, from which a conversation counts as large. */
const LARGE_CONVERSATION_SIZES: SegmentOption<string>[] = [
  { value: '50000', label: '50k' },
  { value: '100000', label: '100k' },
  { value: '150000', label: '150k' },
  { value: '200000', label: '200k' },
  { value: '300000', label: '300k' },
];

/** What resuming a costly conversation does, and what a new session gets. */
@Component({
  selector: 'app-token-savings-resume-card',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <h3 class="card-title">{{ 'Resuming a conversation' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Conversation with an expired cache' | t }}</span>
          <span class="row-hint">{{
            'Agents cache a conversation for a few minutes, up to an hour. Once the cache expires, resuming reads the whole conversation again at the full price.'
              | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="policies"
          [value]="savings().expiredCache"
          (valueChange)="store.change({ expiredCache: $event })"
        />
      </div>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Large conversation' | t }}</span>
          <span class="row-hint">{{
            'Every message of a large conversation reads its whole context again.' | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="policies"
          [value]="savings().largeConversation"
          (valueChange)="store.change({ largeConversation: $event })"
        />
      </div>
      @if (savings().largeConversation !== allow) {
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Large from' | t }}</span>
            <span class="row-hint">{{ 'Tokens in the context of the conversation.' | t }}</span>
          </span>
          <app-segmented-control
            [options]="sizes"
            [value]="'' + savings().largeConversationTokens"
            (valueChange)="store.change({ largeConversationTokens: +$event })"
          />
        </div>
      }
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Summary in the new session' | t }}</span>
          <span class="row-hint">{{
            'A new session started instead of a resume reads the end of the previous conversation, taken from its transcript without asking any model.'
              | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="savings().summarizeNewSession"
          (change)="store.change({ summarizeNewSession: $any($event.target).checked })"
        />
      </label>
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }
  `,
})
export class TokenSavingsResumeCard {
  readonly savings = input.required<TokenSavings>();
  protected readonly store = inject(TokenSavingsStore);
  protected readonly policies = RESUME_POLICIES;
  protected readonly sizes = LARGE_CONVERSATION_SIZES;
  protected readonly allow = ResumePolicy.ResumePolicyAllow;
}
