import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ResizeHandle } from '@shared/resize-handle/resize-handle';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentList } from '../review-comment-list/review-comment-list';
import { ReviewCommentsStore } from '../review-comments-store';
import { ReviewTriageStore } from '../review-triage-store';
import { TriagePanel } from '../triage-panel/triage-panel';
import { ReviewWidthsStore } from '../review-widths-store';
import { SonarIssuesStore } from '../sonar-issues-store';
import { SonarPanel } from '../sonar-panel/sonar-panel';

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
  templateUrl: './review-side-panel.html',
  styleUrl: './review-side-panel.css',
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
