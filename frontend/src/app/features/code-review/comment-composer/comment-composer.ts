import { Component, computed, inject, linkedSignal } from '@angular/core';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { ReviewCommentsStore, type CommentDraft } from '../review-comments-store';

/** Writes a comment on the lines the user picked. */
@Component({
  selector: 'app-comment-composer',
  host: { '[class.hidden]': '!store.draft()' },
  imports: [TranslatePipe, Autofocus, Icon, KeyboardHint],
  templateUrl: './comment-composer.html',
  styleUrl: './comment-composer.css',
})
export class CommentComposer {
  protected readonly store = inject(ReviewCommentsStore);
  protected readonly text = linkedSignal(() => this.store.draft()?.text ?? '');
  protected readonly canAdd = computed(() => this.text().trim() !== '');

  protected nameOf(path: string): string {
    return path.split('/').pop() ?? path;
  }

  /** "L589" or "L585-589"; nothing for a comment on the whole file. */
  protected linesOf(draft: CommentDraft): string {
    const { start, end } = draft.lines;
    if (start === 0) {
      return '';
    }
    return start === end ? `L${start}` : `L${start}-${end}`;
  }

  protected add(): void {
    this.store.addDraft(this.text());
  }
}
