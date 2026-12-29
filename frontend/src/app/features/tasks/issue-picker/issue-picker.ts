import {
  afterNextRender,
  Component,
  DestroyRef,
  ElementRef,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import {
  IssueTrackersStore,
  type IssueTracker,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const SEARCH_DELAY_MILLISECONDS = 250;
const POPOVER_WIDTH_PIXELS = 460;
const POPOVER_GAP_PIXELS = 4;
const WINDOW_MARGIN_PIXELS = 8;

/**
 * Picks an issue of a tracker: the user's open issues first, then any issue
 * found by its key or its words.
 */
@Component({
  selector: 'app-issue-picker',
  imports: [TranslatePipe, Autofocus, Icon],
  templateUrl: './issue-picker.html',
  styleUrl: './issue-picker.css',
})
export class IssuePicker {
  readonly tracker = input.required<IssueTracker>();
  /** Shows the issues as soon as the picker does. */
  readonly openAtStart = input(false);
  readonly picked = output<TrackerIssueSummary>();

  private readonly trigger = viewChild.required<ElementRef<HTMLElement>>('trigger');
  private readonly trackers = inject(IssueTrackersStore);
  protected readonly popoverWidth = POPOVER_WIDTH_PIXELS;
  protected readonly open = signal(false);
  protected readonly query = signal('');
  protected readonly results = signal<TrackerIssueSummary[]>([]);
  protected readonly highlighted = signal(0);
  protected readonly searching = signal(false);
  protected readonly failure = signal('');
  protected readonly position = signal({ left: 0, top: 0 });
  private searchTimer?: ReturnType<typeof setTimeout>;
  /** Counts the searches, so a slow answer never replaces a newer one. */
  private searchCount = 0;

  constructor() {
    inject(DestroyRef).onDestroy(() => clearTimeout(this.searchTimer));
    afterNextRender(() => {
      if (this.openAtStart()) {
        this.toggle();
      }
    });
  }

  protected toggle(): void {
    if (this.open()) {
      this.close();
      return;
    }
    const bounds = this.trigger().nativeElement.getBoundingClientRect();
    this.position.set({
      left: Math.max(
        WINDOW_MARGIN_PIXELS,
        Math.min(bounds.left, window.innerWidth - POPOVER_WIDTH_PIXELS - WINDOW_MARGIN_PIXELS),
      ),
      top: bounds.bottom + POPOVER_GAP_PIXELS,
    });
    this.open.set(true);
    this.search('');
  }

  protected close(): void {
    clearTimeout(this.searchTimer);
    this.open.set(false);
    this.query.set('');
  }

  protected search(query: string): void {
    this.query.set(query);
    clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(
      () => void this.run(query),
      query ? SEARCH_DELAY_MILLISECONDS : 0,
    );
  }

  protected trackerName(): string {
    return this.trackers.nameOf(this.tracker());
  }

  protected pick(issue: TrackerIssueSummary): void {
    this.picked.emit(issue);
    this.close();
  }

  protected navigate(event: KeyboardEvent): void {
    const count = this.results().length;
    switch (event.key) {
      case 'ArrowDown':
      case 'ArrowUp':
        event.preventDefault();
        if (count > 0) {
          const step = event.key === 'ArrowDown' ? 1 : -1;
          this.highlighted.set((this.highlighted() + step + count) % count);
        }
        return;
      case 'Enter': {
        event.preventDefault();
        const issue = this.results()[this.highlighted()];
        if (issue) {
          this.pick(issue);
        }
        return;
      }
      case 'Escape':
        // Closes the picker, not the dialog around it.
        event.stopPropagation();
        this.close();
    }
  }

  private async run(query: string): Promise<void> {
    const search = ++this.searchCount;
    this.searching.set(true);
    try {
      const results = await this.trackers.search(this.tracker(), query);
      if (search === this.searchCount) {
        this.results.set(results);
        this.highlighted.set(0);
        this.failure.set('');
      }
    } catch (error) {
      if (search === this.searchCount) {
        this.results.set([]);
        this.failure.set(readFailure(error).message);
      }
    } finally {
      if (search === this.searchCount) {
        this.searching.set(false);
      }
    }
  }
}
