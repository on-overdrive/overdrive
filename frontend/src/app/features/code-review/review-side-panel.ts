import { Component, computed, effect, inject, signal } from '@angular/core';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { I18nStore } from '@shared/i18n/i18n-store';
import { ReviewCommentList } from './review-comment-list';
import { ReviewCommentsStore } from './review-comments-store';
import { TriagePanel } from './triage-panel';

type SidePanelView = 'analysis' | 'comments';

/** The analysis of the agent, or the comments of the user. */
@Component({
  selector: 'app-review-side-panel',
  imports: [SegmentedControl, TriagePanel, ReviewCommentList],
  template: `
    <app-segmented-control [options]="options()" [(value)]="view" />
    @switch (view()) {
      @case ('analysis') {
        <app-triage-panel />
      }
      @case ('comments') {
        <app-review-comment-list />
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
    }
    app-segmented-control {
      padding: var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
    }
    app-triage-panel,
    app-review-comment-list {
      flex: 1;
      min-height: 0;
    }
  `,
})
export class ReviewSidePanel {
  private readonly comments = inject(ReviewCommentsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly view = signal<SidePanelView>('analysis');

  protected readonly options = computed<SegmentOption<SidePanelView>[]>(() => [
    { value: 'analysis', label: 'Analysis', icon: 'sparkle' },
    {
      value: 'comments',
      label: this.i18n.t('Comments ({count})', { count: this.comments.comments().length }),
      icon: 'comment',
    },
  ]);

  constructor() {
    effect(() => {
      if (this.comments.draft()) {
        this.view.set('comments');
      }
    });
  }
}
