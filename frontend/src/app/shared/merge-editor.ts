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
import type { EditorSelectionRange, MountedMergeEditor } from './merge-editor-setup';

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
 * the right, editable, with syntax colours; or unified, in one column with
 * the removed lines between the others. Clicking a line number picks it.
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
  /** One column rather than side by side; changing it mounts the editor again. */
  readonly unified = input(false);
  /** Opens the search each time it grows. */
  readonly searchRequest = input(0);
  readonly currentChange = output<string>();
  readonly linesChosen = output<ChosenLines>();
  readonly saveRequested = output<void>();

  private readonly editor = signal<MountedMergeEditor | undefined>(undefined);

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    const destroyRef = inject(DestroyRef);
    const rendered = signal(false);
    afterNextRender(() => rendered.set(true));
    // Mounted once on screen, and again in the other view when it changes.
    // The text, the notes and the cursor carry over; the undo history, which
    // belongs to the editor, starts afresh.
    let carriedSelection: EditorSelectionRange | undefined;
    effect((onCleanup) => {
      const unified = this.unified();
      if (!rendered()) {
        return;
      }
      let cancelled = false;
      void import('./merge-editor-setup').then(({ mountMergeEditor }) => {
        if (cancelled || destroyRef.destroyed) {
          return;
        }
        this.editor.set(
          untracked(() =>
            mountMergeEditor(host.nativeElement, {
              path: this.path(),
              base: this.base(),
              current: this.current(),
              unified,
              selection: carriedSelection,
              changed: (current) => this.currentChange.emit(current),
              linesChosen: (lines) => this.linesChosen.emit(lines),
              saveRequested: () => this.saveRequested.emit(),
            }),
          ),
        );
      });
      onCleanup(() => {
        cancelled = true;
        const editor = untracked(() => this.editor());
        carriedSelection = editor?.selection() ?? carriedSelection;
        editor?.destroy();
        this.editor.set(undefined);
      });
    });
    effect(() => {
      const [base, current] = [this.base(), this.current()];
      untracked(() => this.editor())?.setDocuments(base, current);
    });
    effect(() => this.editor()?.setAnnotations(this.annotations()));
    effect(() => this.editor()?.setInlineSlot(this.inlineSlot()));
    // A line to show and a search to open are each done once, by the editor
    // mounted then or by the next one, not again when it is mounted anew.
    let shownReveal: RevealedLine | undefined;
    effect(() => {
      const [editor, revealed] = [this.editor(), this.revealed()];
      if (editor && revealed && revealed !== shownReveal) {
        shownReveal = revealed;
        editor.reveal(revealed.side, revealed.line);
      }
    });
    let openedSearch = 0;
    effect(() => {
      const [editor, request] = [this.editor(), this.searchRequest()];
      if (editor && request > openedSearch) {
        openedSearch = request;
        editor.openSearch();
      }
    });
  }
}
