import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  computed,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { MatchHighlight } from '../match-highlight';
import { findInMessages, revealMatch } from '../message-search';

/** Finds a text in the messages of a chat, and goes from a match to the next. */
@Component({
  selector: 'app-chat-search-bar',
  imports: [IconButton, TranslatePipe],
  host: { role: 'search', '(keydown.escape)': 'closeOnEscape($event)' },
  templateUrl: './chat-search-bar.html',
  styleUrl: './chat-search-bar.css',
})
export class ChatSearchBar {
  /** The list of the messages, which scrolls. */
  readonly list = input.required<HTMLElement>();
  readonly closed = output();

  protected readonly query = signal('');
  protected readonly matches = signal<Range[]>([]);
  protected readonly position = signal(0);
  private readonly current = computed<Range | undefined>(() => this.matches()[this.position()]);
  private readonly field = viewChild.required<ElementRef<HTMLInputElement>>('field');
  private readonly highlight = new MatchHighlight();
  private refreshFrame = 0;

  constructor() {
    // The agent writes on and tools open while the search shows.
    const observer = new MutationObserver(() => {
      cancelAnimationFrame(this.refreshFrame);
      this.refreshFrame = requestAnimationFrame(() => this.refresh());
    });
    afterNextRender(() => {
      this.focus();
      observer.observe(this.list(), { childList: true, characterData: true, subtree: true });
    });
    inject(DestroyRef).onDestroy(() => {
      observer.disconnect();
      cancelAnimationFrame(this.refreshFrame);
      this.highlight.clear();
    });
  }

  /** Takes the keyboard, with the last search ready to be replaced. */
  focus(): void {
    const field = this.field().nativeElement;
    field.focus();
    field.select();
  }

  protected search(query: string): void {
    this.query.set(query);
    this.refresh();
    this.reveal();
  }

  protected stepOnEnter(event: Event, direction: -1 | 1): void {
    // Enter also ends the composition of a character, in Japanese for instance.
    if (!(event as KeyboardEvent).isComposing) {
      event.preventDefault();
      this.step(direction);
    }
  }

  /** Goes to the match before or after the current one, going round. */
  protected step(direction: -1 | 1): void {
    const count = this.matches().length;
    if (count > 0) {
      this.position.update((position) => (position + direction + count) % count);
      this.highlight.show(this.matches(), this.current());
      this.reveal();
    }
  }

  protected closeOnEscape(event: Event): void {
    if (!(event as KeyboardEvent).isComposing) {
      event.preventDefault();
      event.stopPropagation();
      this.closed.emit();
    }
  }

  /** Searches again, staying on the current match when it is still one. */
  private refresh(): void {
    const previous = this.current();
    const [node, offset] = [previous?.startContainer, previous?.startOffset];
    const matches = findInMessages(this.list(), this.query());
    const kept = matches.findIndex(
      (match) => match.startContainer === node && match.startOffset === offset,
    );
    this.matches.set(matches);
    this.position.set(kept >= 0 ? kept : this.firstInView(matches));
    this.highlight.show(matches, this.current());
  }

  /** The first match from the top of what shows, or else the last one above. */
  private firstInView(matches: readonly Range[]): number {
    const top = this.list().getBoundingClientRect().top;
    const index = matches.findIndex((match) => match.getBoundingClientRect().bottom > top);
    return index >= 0 ? index : Math.max(0, matches.length - 1);
  }

  private reveal(): void {
    const current = this.current();
    if (current) {
      revealMatch(current, this.list());
    }
  }
}
