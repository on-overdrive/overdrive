import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { ResizeHandle } from '@shared/resize-handle';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentList } from './review-comment-list';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewTriageStore } from './review-triage-store';
import { TriagePanel } from './triage-panel';
import { ReviewWidthsStore } from './review-widths-store';
import { SonarIssuesStore } from './sonar-issues-store';
import { SonarPanel } from './sonar-panel';

type SidePanelView = 'analysis' | 'comments' | 'sonar';

/** The width a tab takes with its label and its count, in the longest language, in pixels. */
const TAB_WIDTH = 125;

/**
 * The analysis of the agent, the comments of the user, or the issues of
 * Sonar once it is connected. With none, it folds to a strip of icons and
 * leaves its width to the code.
 */
@Component({
  selector: 'app-review-side-panel',
  imports: [
    SegmentedControl,
    TriagePanel,
    ReviewCommentList,
    SonarPanel,
    Icon,
    IconButton,
    ResizeHandle,
    TranslatePipe,
  ],
  host: { '[class.expanded]': 'expanded()' },
  template: `
    @if (expanded()) {
      <app-resize-handle
        class="handle"
        [label]="'Resize the analysis and the comments' | t"
        (moved)="widths.resizeSidePanel($event)"
        (reset)="widths.resetSidePanel()"
      />
      <header>
        <app-segmented-control [options]="options()" [compact]="compact()" [(value)]="view" />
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
        @case ('sonar') {
          <app-sonar-panel />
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
        @if (sonar.connected()) {
          <button
            type="button"
            [attr.title]="'Sonar ({count})' | t: { count: sonar.count() }"
            [attr.aria-label]="'Sonar ({count})' | t: { count: sonar.count() }"
            (click)="open('sonar')"
          >
            <app-icon name="gauge" [size]="16" />
            @if (sonar.count() > 0) {
              <span class="badge" aria-hidden="true">{{ sonar.count() }}</span>
            }
          </button>
        }
      </div>
    }
  `,
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
      width: 40px;
      min-height: 0;
    }
    :host(.expanded) {
      width: var(--review-side-width, 280px);
    }
    .handle {
      left: -5px;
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
    app-review-comment-list,
    app-sonar-panel {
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
      padding: 0 4px;
      border-radius: 999px;
      background: var(--color-accent);
      color: var(--color-on-accent);
      font-size: 9px;
      font-weight: 600;
      line-height: 14px;
      text-align: center;
    }
  `,
})
export class ReviewSidePanel {
  private readonly comments = inject(ReviewCommentsStore);
  protected readonly widths = inject(ReviewWidthsStore);
  private readonly triage = inject(ReviewTriageStore);
  protected readonly sonar = inject(SonarIssuesStore);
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
    ...(this.sonar.connected()
      ? [
          {
            value: 'sonar' as const,
            label: this.i18n.t('Sonar ({count})', { count: this.sonar.count() }),
            icon: 'gauge' as const,
          },
        ]
      : []),
  ]);

  /** Whether the panel is too narrow for the label of every tab. */
  protected readonly compact = computed(
    () => this.widths.sidePanel() < this.options().length * TAB_WIDTH,
  );

  constructor() {
    // An analysis starting needs the panel; a comment is written in the code.
    effect(() => {
      if (this.triage.pending()) {
        this.open('analysis');
      }
    });
    // The issues of Sonar are read for each task, branch or pull request shown.
    effect(() => {
      if (this.sonar.connected() && this.sonar.target() !== '') {
        untracked(() => void this.sonar.load());
      }
    });
  }

  protected open(view: SidePanelView): void {
    this.view.set(view);
    this.expanded.set(true);
  }
}
