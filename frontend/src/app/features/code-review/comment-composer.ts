import { Component, computed, inject, linkedSignal } from '@angular/core';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { KeyboardHint } from '@shared/keyboard-hint';
import { ReviewCommentsStore, type CommentDraft } from './review-comments-store';

/** Writes a comment on the lines the user picked. */
@Component({
  selector: 'app-comment-composer',
  host: { '[class.hidden]': '!store.draft()' },
  imports: [TranslatePipe, Autofocus, Icon, KeyboardHint],
  template: `
    @if (store.draft(); as draft) {
      <div class="card">
        <div class="location" [title]="draft.path">
          <app-icon name="comment" [size]="12" />
          <span class="name monospace">{{ nameOf(draft.path) }}</span>
          @if (linesOf(draft); as lines) {
            <span class="lines monospace">{{ lines }}</span>
          }
        </div>
        <textarea
          rows="3"
          autofocus
          [placeholder]="'What should the agent change?' | t"
          [value]="text()"
          (input)="text.set($any($event.target).value)"
          (keydown.control.enter)="add()"
          (keydown.meta.enter)="add()"
          (keydown.escape)="store.cancelDraft(); $event.stopPropagation()"
        ></textarea>
        <div class="footer">
          <app-keyboard-hint shortcut="Mod+Enter" />
          <span class="spacer"></span>
          <button type="button" class="button small" (click)="store.cancelDraft()">
            {{ 'Cancel' | t }}
          </button>
          <button type="button" class="button small primary" [disabled]="!canAdd()" (click)="add()">
            {{ 'Add the comment' | t }}
          </button>
        </div>
      </div>
    }
  `,
  styles: `
    :host {
      display: block;
      padding: var(--space-3);
      border-bottom: 1px solid var(--color-border);
    }
    :host(.hidden) {
      display: none;
    }
    /* Under a line of the editor, set in from the gutter like the notes. */
    :host(.inline) {
      padding: var(--space-3) var(--space-4);
      border-bottom: none;
      font-family: var(--font-sans);
      white-space: normal;
    }
    .card {
      display: flex;
      flex-direction: column;
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-field);
      transition: border-color 120ms;
    }
    .card:focus-within {
      border-color: var(--color-accent);
    }
    .location {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      min-width: 0;
      padding: var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .name {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .lines {
      flex: none;
      padding: 0 var(--space-1);
      border-radius: var(--radius-sm);
      background: var(--color-accent-soft);
      color: var(--color-accent-strong);
    }
    textarea {
      min-height: 64px;
      max-height: 240px;
      padding: var(--space-2) var(--space-3);
      border: none;
      outline: none;
      background: none;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      line-height: 1.5;
      resize: none;
      field-sizing: content;
    }
    textarea::placeholder {
      color: var(--color-text-subtle);
    }
    .footer {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-2) var(--space-3);
    }
    .spacer {
      flex: 1;
    }
  `,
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
