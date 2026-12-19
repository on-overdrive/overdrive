import { Component, computed, input } from '@angular/core';
import type { ColoredText } from '../code-highlighting';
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
  styles: `
    :host {
      display: grid;
      grid-template-columns: 40px 40px 16px 1fr;
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      line-height: 18px;
      user-select: text;
    }
    :host([data-kind='addition']) {
      background: var(--color-diff-addition);
    }
    :host([data-kind='deletion']) {
      background: var(--color-diff-deletion);
    }
    .number {
      padding-right: var(--space-3);
      color: var(--color-text-subtle);
      text-align: right;
      user-select: none;
    }
    .sign {
      color: var(--color-text-subtle);
      text-align: center;
      user-select: none;
    }
    :host([data-kind='addition']) .sign {
      color: var(--color-diff-addition-strong);
    }
    :host([data-kind='deletion']) .sign {
      color: var(--color-diff-deletion-strong);
    }
    .content {
      white-space: pre-wrap;
      word-break: break-all;
    }
  `,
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
