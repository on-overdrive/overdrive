import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import type { MountedMergeEditor } from './merge-editor-setup';

/** The side of a review: the base branch, or the worktree. */
export type ReviewSide = 'base' | 'current';

/** A note shown under a line of one side. */
export interface LineAnnotation {
  side: ReviewSide;
  line: number;
  label: string;
  text: string;
  /** Colours the note: comment, bug, risk, question or suggestion. */
  tone: string;
}

/**
 * An element the page shows inside the editor, under a line of one side,
 * such as the composer of a comment: it scrolls with the code.
 */
export interface InlineSlot {
  side: ReviewSide;
  line: number;
  element: HTMLElement;
}

/** Lines the user picked to comment on, and their text. */
export interface ChosenLines {
  side: ReviewSide;
  start: number;
  end: number;
  text: string;
}

/** A line to bring into view; the count lets the same line be shown again. */
export interface RevealedLine {
  side: ReviewSide;
  line: number;
  count: number;
}

/**
 * A file side by side: the base on the left, read only, and the worktree on
 * the right, editable, with syntax colours. Clicking a line number picks it.
 */
@Component({
  selector: 'app-merge-editor',
  template: '',
  host: { '[class.fit]': 'fit()' },
  styles: `
    :host {
      display: block;
      min-height: 0;
      overflow: hidden;
      background: var(--color-field);
    }
    :host ::ng-deep .cm-mergeView {
      height: 100%;
    }
    :host(.fit) {
      overflow: visible;
    }
    :host(.fit) ::ng-deep .cm-mergeView {
      height: auto;
      overflow: visible;
    }
  `,
})
export class MergeEditor {
  readonly path = input.required<string>();
  readonly base = input.required<string>();
  readonly current = input.required<string>();
  readonly annotations = input<LineAnnotation[]>([]);
  readonly inlineSlot = input<InlineSlot | undefined>(undefined);
  readonly revealed = input<RevealedLine>();
  /** Grows with the file, for a page that scrolls, rather than scrolling itself. */
  readonly fit = input(false);
  /** Opens the search each time it grows. */
  readonly searchRequest = input(0);
  readonly currentChange = output<string>();
  readonly linesChosen = output<ChosenLines>();
  readonly saveRequested = output<void>();

  private readonly editor = signal<MountedMergeEditor | undefined>(undefined);

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    const destroyRef = inject(DestroyRef);
    afterNextRender(async () => {
      const { mountMergeEditor } = await import('./merge-editor-setup');
      if (destroyRef.destroyed) {
        return;
      }
      this.editor.set(
        mountMergeEditor(host.nativeElement, {
          path: this.path(),
          base: this.base(),
          current: this.current(),
          changed: (current) => this.currentChange.emit(current),
          linesChosen: (lines) => this.linesChosen.emit(lines),
          saveRequested: () => this.saveRequested.emit(),
        }),
      );
    });
    effect(() => {
      const [base, current] = [this.base(), this.current()];
      untracked(() => this.editor())?.setDocuments(base, current);
    });
    effect(() => this.editor()?.setAnnotations(this.annotations()));
    effect(() => this.editor()?.setInlineSlot(this.inlineSlot()));
    effect(() => {
      const revealed = this.revealed();
      if (revealed) {
        this.editor()?.reveal(revealed.side, revealed.line);
      }
    });
    effect(() => {
      if (this.searchRequest() > 0) {
        this.editor()?.openSearch();
      }
    });
    destroyRef.onDestroy(() => this.editor()?.destroy());
  }
}
