import { Component, computed, input } from '@angular/core';
import { defaultAvatarColor, defaultAvatarLetter, readableTextColor } from './avatar-colors';

/** A rounded colored square with the letter of a project. */
@Component({
  selector: 'app-project-avatar',
  template: '{{ shownLetter() }}',
  host: {
    'aria-hidden': 'true',
    '[style.background]': 'shownColor()',
    '[style.color]': 'textColor()',
    '[style.width.px]': 'size()',
    '[style.height.px]': 'size()',
    '[style.font-size.px]': 'fontSize()',
  },
  styles: `
    :host {
      display: inline-flex;
      flex: none;
      align-items: center;
      justify-content: center;
      border-radius: 28%;
      font-weight: 700;
      letter-spacing: -0.02em;
      line-height: 1;
      box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.12);
      user-select: none;
    }
  `,
})
export class ProjectAvatar {
  readonly name = input.required<string>();
  readonly color = input('');
  readonly letter = input('');
  readonly size = input(20);

  protected readonly shownColor = computed(() => this.color() || defaultAvatarColor(this.name()));
  protected readonly shownLetter = computed(
    () => this.letter() || defaultAvatarLetter(this.name()),
  );
  protected readonly textColor = computed(() => readableTextColor(this.shownColor()));
  /** Two letters need a smaller size to fit. */
  protected readonly fontSize = computed(() =>
    Math.round(this.size() * ([...this.shownLetter()].length > 1 ? 0.42 : 0.55)),
  );
}
