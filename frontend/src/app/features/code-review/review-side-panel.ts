import { Component, computed, effect, inject, signal } from '@angular/core';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentList } from './review-comment-list';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewTriageStore } from './review-triage-store';
import { TriagePanel } from './triage-panel';

type SidePanelView = 'analysis' | 'comments';

/**
 * The analysis of the agent, or the comments of the user. With neither, it
 * folds to a strip of icons and leaves its width to the code.
 */
@Component({
  selector: 'app-review-side-panel',
  imports: [SegmentedControl, TriagePanel, ReviewCommentList, Icon, IconButton, TranslatePipe],
  host: { '[class.expanded]': 'expanded()' },
  template: `
    @if (expanded()) {
      <header>
        <app-segmented-control [options]="options()" [(value)]="view" />
        <app-icon-button
          icon="chevronRight"
          label="Fold the analysis and the comments"
          [size]="14"
          (pressed)="expanded.set(false)"
        />
      </header>
      @switch (view()) {
        @case ('analysis') {
          <app-triage-panel />
        }
        @case ('comments') {
          <app-review-comment-list />
        }
      }
    } @else {
      <div class="rail">
        <button
          type="button"
          [attr.title]="'Analysis' | t"
          [attr.aria-label]="'Analysis' | t"
          (click)="open('analysis')"
        >
          <app-icon name="sparkle" [size]="16" />
        </button>
        <button
          type="button"
          [attr.title]="'Comments ({count})' | t: { count: commentCount() }"
          [attr.aria-label]="'Comments ({count})' | t: { count: commentCount() }"
          (click)="open('comments')"
        >
          <app-icon name="comment" [size]="16" />
          @if (commentCount() > 0) {
            <span class="badge" aria-hidden="true">{{ commentCount() }}</span>
          }
        </button>
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      width: 40px;
      min-height: 0;
    }
    :host(.expanded) {
      width: clamp(220px, 22vw, 280px);
    }
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-2);
      padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
    }
    app-triage-panel,
    app-review-comment-list {
      flex: 1;
      min-height: 0;
    }
    .rail {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-3) 0;
    }
    .rail button {
      position: relative;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 28px;
      height: 28px;
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .rail button:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .badge {
      position: absolute;
      top: -2px;
      right: -3px;
      min-width: 14px;
      height: 14px;
      padding: 0 3px;
      border-radius: 999px;
      background: var(--color-accent);
      color: var(--color-on-accent);
      font-size: 9px;
      font-weight: 700;
      line-height: 14px;
      text-align: center;
    }
  `,
})
export class ReviewSidePanel {
  private readonly comments = inject(ReviewCommentsStore);
  private readonly triage = inject(ReviewTriageStore);
  private readonly i18n = inject(I18nStore);
  protected readonly view = signal<SidePanelView>('analysis');
  protected readonly commentCount = computed(() => this.comments.comments().length);
  /** Open when there is something to read; the user folds or opens it at will. */
  protected readonly expanded = signal(
    this.commentCount() > 0 || this.triage.triage() !== undefined || this.triage.pending(),
  );

  protected readonly options = computed<SegmentOption<SidePanelView>[]>(() => [
    { value: 'analysis', label: 'Analysis', icon: 'sparkle' },
    {
      value: 'comments',
      label: this.i18n.t('Comments ({count})', { count: this.commentCount() }),
      icon: 'comment',
    },
  ]);

  constructor() {
    // An analysis starting needs the panel; a comment is written in the code.
    effect(() => {
      if (this.triage.pending()) {
        this.open('analysis');
      }
    });
  }

  protected open(view: SidePanelView): void {
    this.view.set(view);
    this.expanded.set(true);
  }
}
