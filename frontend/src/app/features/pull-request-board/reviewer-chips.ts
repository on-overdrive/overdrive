import { Component, input } from '@angular/core';
import type { Reviewer } from '@backend/features/reviews';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { REVIEWER_LOOKS } from './review-looks';

/** The reviewers of a pull request, each with where they stand. */
@Component({
  selector: 'app-reviewer-chips',
  imports: [TranslatePipe, Icon],
  template: `
    @for (reviewer of reviewers(); track reviewer.login) {
      @let look = REVIEWER_LOOKS[reviewer.state] ?? REVIEWER_LOOKS['none'];
      <span
        class="chip"
        [class.outdated]="reviewer.outdated"
        [style.--chip-color]="look.color"
        [title]="
          (reviewer.outdated ? '{login}: {state}, before the latest commits' : '{login}: {state}')
            | t: { login: reviewer.login, state: (look.label | t) }
        "
      >
        <app-icon [name]="look.icon" [size]="11" />
        {{ reviewer.login }}
      </span>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
    }
    .chip {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      padding: 1px 6px;
      border: 1px solid color-mix(in srgb, var(--chip-color) 35%, transparent);
      border-radius: 999px;
      background: color-mix(in srgb, var(--chip-color) 10%, transparent);
      color: var(--color-text);
      font-size: var(--text-xs);
    }
    .chip app-icon {
      color: var(--chip-color);
    }
    .outdated {
      border-style: dashed;
      opacity: 0.75;
    }
  `,
})
export class ReviewerChips {
  readonly reviewers = input.required<Reviewer[]>();
  protected readonly REVIEWER_LOOKS = REVIEWER_LOOKS;
}
