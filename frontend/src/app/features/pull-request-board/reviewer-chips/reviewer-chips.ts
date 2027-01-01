import { Component, input } from '@angular/core';
import type { Reviewer } from '@backend/features/reviews';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { REVIEWER_LOOKS } from '../review-looks';

/** The reviewers of a pull request, each with where they stand. */
@Component({
  selector: 'app-reviewer-chips',
  imports: [TranslatePipe, Icon],
  templateUrl: './reviewer-chips.html',
  styleUrl: './reviewer-chips.css',
})
export class ReviewerChips {
  readonly reviewers = input.required<Reviewer[]>();
  protected readonly REVIEWER_LOOKS = REVIEWER_LOOKS;
}
