import { Component, computed, inject, linkedSignal } from '@angular/core';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentsStore, type CommentDraft } from './review-comments-store';

/** Writes a comment on the lines the user picked. */
@Component({
  selector: 'app-comment-composer',
  host: { '[class.hidden]': '!store.draft()' },
  imports: [TranslatePipe, Autofocus],
  template: `
    @if (store.draft(); as draft) {
      <span class="location monospace">{{ location(draft) }}</span>
      <textarea
        class="input"
        rows="4"
        autofocus
        [placeholder]="'What should the agent change?' | t"
        [value]="text()"
        (input)="text.set($any($event.target).value)"
        (keydown.control.enter)="add()"
        (keydown.meta.enter)="add()"
        (keydown.escape)="store.cancelDraft(); $event.stopPropagation()"
      ></textarea>
      <div class="actions">
        <button type="button" class="button" (click)="store.cancelDraft()">
          {{ 'Cancel' | t }}
        </button>
        <button type="button" class="button primary" [disabled]="!canAdd()" (click)="add()">
          {{ 'Add the comment' | t }}
        </button>
      </div>
    }
  `,
  styles: `
    :host {
      display: grid;
      gap: var(--space-2);
      padding: var(--space-3);
      border-bottom: 1px solid var(--color-border);
      background: var(--color-surface-raised);
    }
    :host(.hidden) {
      display: none;
    }
    .location {
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    textarea {
      resize: vertical;
    }
    .actions {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-2);
    }
  `,
})
export class CommentComposer {
  protected readonly store = inject(ReviewCommentsStore);
  protected readonly text = linkedSignal(() => this.store.draft()?.text ?? '');
  protected readonly canAdd = computed(() => this.text().trim() !== '');

  protected location(draft: CommentDraft): string {
    const { start, end } = draft.lines;
    if (start === 0) {
      return draft.path;
    }
    return start === end ? `${draft.path}:${start}` : `${draft.path}:${start}-${end}`;
  }

  protected add(): void {
    this.store.addDraft(this.text());
  }
}
