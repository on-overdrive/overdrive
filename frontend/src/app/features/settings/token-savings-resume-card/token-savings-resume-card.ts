import { Component, inject, input } from '@angular/core';
import { ResumePolicy, type TokenSavings } from '@backend/features/tasks';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TokenSavingsStore } from '../token-savings-store';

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
  templateUrl: './token-savings-resume-card.html',
  styleUrls: ['../settings-card.css'],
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
