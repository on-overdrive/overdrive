import { Component, computed, input } from '@angular/core';
import type { ColoredText } from '../../code-highlighting';
import { DiffLineKind, type DiffLine as DiffLineModel } from '@backend/domain';

const SIGNS: Record<string, string> = {
  [DiffLineKind.DiffLineKindAddition]: '+',
  [DiffLineKind.DiffLineKindDeletion]: '−',
  [DiffLineKind.DiffLineKindContext]: ' ',
};

/** One line of a diff with its old and new line numbers. */
@Component({
  selector: 'app-diff-line',
  template: `
    <span class="number">{{ line().oldNumber || '' }}</span>
    <span class="number">{{ line().newNumber || '' }}</span>
    <span class="sign">{{ sign() }}</span>
    <span class="content">
      @for (part of parts(); track $index) {
        <span [class]="part.classes">{{ part.text }}</span>
      }
    </span>
  `,
  host: { '[attr.data-kind]': 'line().kind' },
  styleUrl: './diff-line.css',
})
export class DiffLine {
  readonly line = input.required<DiffLineModel>();
  /** The parts of the line with their colours, once they are read. */
  readonly colors = input<ColoredText[]>();
  /** Colours of an earlier version of the line are left out until the new ones come. */
  protected readonly parts = computed<ColoredText[]>(() => {
    const content = this.line().content;
    const colors = this.colors();
    return colors?.map(({ text }) => text).join('') === content
      ? colors
      : [{ text: content, classes: '' }];
  });
  protected readonly sign = computed(() => SIGNS[this.line().kind] ?? ' ');
}
