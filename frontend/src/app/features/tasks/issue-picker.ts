import { Component, DestroyRef, inject, input, output, signal } from '@angular/core';
import {
  IssueTrackersStore,
  type IssueTracker,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon';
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
  template: `
    <button
      type="button"
      class="button ghost small trigger"
      [attr.aria-expanded]="open()"
      (click)="toggle($event)"
    >
      <app-icon name="search" [size]="12" />
      {{ 'Pick a {tracker} issue' | t: { tracker: trackerName() } }}
    </button>
    @if (open()) {
      <div class="backdrop" (click)="close()"></div>
      <div
        class="popover"
        role="dialog"
        [attr.aria-label]="'Pick a {tracker} issue' | t: { tracker: trackerName() }"
        [style.left.px]="position().left"
        [style.top.px]="position().top"
        [style.width.px]="popoverWidth"
      >
        <input
          class="text-input"
          autofocus
          role="combobox"
          aria-expanded="true"
          [placeholder]="'Search by key or words — empty lists your open issues' | t"
          [value]="query()"
          (input)="search($any($event.target).value)"
          (keydown)="navigate($event)"
        />
        <ul role="listbox">
          @for (issue of results(); track issue.key; let index = $index) {
            <li
              role="option"
              [attr.aria-selected]="index === highlighted()"
              (mousedown)="$event.preventDefault(); pick(issue)"
              (mouseenter)="highlighted.set(index)"
            >
              <span class="key">{{ issue.key }}</span>
              <span class="summary">{{ issue.summary }}</span>
              <span class="status" [attr.data-category]="issue.statusCategory">{{
                issue.status
              }}</span>
            </li>
          } @empty {
            <li class="note">
              {{
                failure() ||
                  (searching()
                    ? 'Searching…'
                    : query()
                      ? 'No issue matches'
                      : 'No open issue assigned to you')
              }}
            </li>
          }
        </ul>
      </div>
    }
  `,
  styles: `
    .trigger {
      color: var(--color-text-muted);
    }
    .backdrop {
      position: fixed;
      inset: 0;
      z-index: 139;
    }
    .popover {
      position: fixed;
      z-index: 140;
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      padding: var(--space-3);
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-md);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-overlay);
    }
    ul {
      max-height: 280px;
      margin: 0;
      padding: 0;
      overflow-y: auto;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-height: 32px;
      padding: 0 var(--space-4);
      border-radius: var(--radius-sm);
      cursor: pointer;
    }
    li[aria-selected='true'] {
      background: var(--color-hover);
    }
    .key {
      flex: none;
      color: var(--color-accent);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .summary {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .status {
      flex: none;
      padding: 0 var(--space-3);
      border-radius: var(--radius-sm);
      background: var(--color-active);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .status[data-category='indeterminate'] {
      color: var(--color-info);
    }
    .status[data-category='done'] {
      color: var(--color-success);
    }
    .note {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      cursor: default;
    }
  `,
})
export class IssuePicker {
  readonly tracker = input.required<IssueTracker>();
  readonly picked = output<TrackerIssueSummary>();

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
  }

  protected toggle(event: MouseEvent): void {
    if (this.open()) {
      this.close();
      return;
    }
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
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
