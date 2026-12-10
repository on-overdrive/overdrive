import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  MergeEditor,
  type ChosenLines,
  type InlineSlot,
  type LineAnnotation,
} from '@shared/merge-editor';
import { CommentComposer } from './comment-composer';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { SEVERITY_LABELS } from './review-looks';
import { ReviewTriageStore } from './review-triage-store';
import { ReviewViewedStore } from './review-viewed-store';

/** An editor is mounted this far before it scrolls into view. */
const MOUNT_MARGIN = '800px 0px';
/** The height kept for a file not mounted yet, from its count of changed lines. */
const ESTIMATED_LINE_HEIGHT = 20;
const ESTIMATED_MAXIMUM_LINES = 300;
const ESTIMATED_CONTEXT_LINES = 10;

/**
 * A changed file side by side, editable on the right, with its notes. In the
 * continuous review it grows with the file, and its editor is only mounted
 * and its versions only read once it comes near the screen.
 */
@Component({
  selector: 'app-review-file-section',
  imports: [TranslatePipe, MergeEditor, EmptyState, CommentComposer, Icon],
  host: {
    '[class.continuous]': 'continuous()',
    '[class.collapsed]': 'collapsed()',
    '[class.selected]': 'continuous() && files.selectedPath() === path()',
    '[attr.data-path]': 'path()',
    '(focusin)': 'files.select(path())',
  },
  template: `
    <header>
      <button
        type="button"
        class="fold"
        [attr.aria-expanded]="!collapsed()"
        [attr.aria-label]="(collapsed() ? 'Expand the file' : 'Collapse the file') | t"
        [title]="(collapsed() ? 'Expand the file' : 'Collapse the file') | t"
        (click)="toggleCollapsed()"
      >
        <app-icon [name]="collapsed() ? 'chevronRight' : 'chevronDown'" [size]="12" />
      </button>
      <span class="path monospace" [title]="path()">
        @if (directory()) {
          <span class="directory">{{ directory() }}/</span>
        }
        {{ name() }}
      </span>
      @if (change(); as change) {
        <span class="additions">+{{ change.additions }}</span>
        <span class="deletions">−{{ change.deletions }}</span>
      }
      <span class="spacer"></span>
      @if (files.isDirty(path())) {
        <span class="unsaved">{{ 'Unsaved' | t }}</span>
        <button type="button" class="button small" (click)="files.discard(path())">
          {{ 'Discard' | t }}
        </button>
        <button
          type="button"
          class="button small primary"
          [disabled]="files.savingPaths().has(path())"
          (click)="files.save(path())"
        >
          {{ 'Save' | t }}
        </button>
      } @else if (!continuous() && !collapsed()) {
        <span class="hint">{{ 'Click a line number to comment' | t }}</span>
      }
      <label class="viewed" [class.checked]="viewed()">
        <input type="checkbox" [checked]="viewed()" (change)="toggleViewed()" />
        {{ 'Viewed' | t }}
      </label>
    </header>
    @if (collapsed()) {
      @if (continuous()) {
        <!-- The header alone stands for a folded file of the continuous review. -->
      } @else if (viewed()) {
        <app-empty-state
          icon="check"
          title="Marked as viewed"
          description="Its changes fold away until they change again."
        />
      } @else {
        <app-empty-state
          icon="chevronRight"
          title="Collapsed"
          description="Expand the file to see its changes."
        />
      }
    } @else {
      @if (file()?.changedOnDisk) {
        <p class="warning">
          {{ 'The file changed on disk while you edited it.' | t }}
          <button type="button" class="link" (click)="files.discard(path())">
            {{ 'Load the version on disk' | t }}
          </button>
        </p>
      }
      @if (file()?.error; as error) {
        <p class="warning">{{ error }}</p>
      } @else if (change()?.binary || file()?.versions?.unreadable) {
        <app-empty-state icon="file" title="This file cannot be shown as text" />
      } @else if (near() && file()?.versions; as versions) {
        <app-merge-editor
          [path]="path()"
          [base]="versions.base"
          [current]="files.currentOf(path())"
          [annotations]="annotations()"
          [inlineSlot]="inlineSlot()"
          [revealed]="revealed()"
          [fit]="continuous()"
          [unified]="files.diffStyle() === 'unified'"
          [searchRequest]="searchRequest()"
          (currentChange)="files.edit(path(), $event)"
          (linesChosen)="comment($event)"
          (saveRequested)="files.save(path())"
        />
      } @else {
        <div class="placeholder" [style.height.px]="continuous() ? estimatedHeight() : null"></div>
      }
    }
    <!-- Drawn here, then shown by the editor under the lines it is about. -->
    @if (draftHere()) {
      <app-comment-composer #composer class="inline" />
    }
  `,
  styleUrl: './review-file-section.css',
})
export class ReviewFileSection {
  readonly path = input.required<string>();
  /** Part of the review showing every file one under the other. */
  readonly continuous = input(false);
  /** The user marked the file as viewed, or not any more. */
  readonly viewedChange = output<boolean>();

  protected readonly files = inject(ReviewFilesStore);
  private readonly comments = inject(ReviewCommentsStore);
  private readonly triage = inject(ReviewTriageStore);
  private readonly i18n = inject(I18nStore);
  private readonly viewedFiles = inject(ReviewViewedStore);
  protected readonly viewed = computed(() => this.viewedFiles.viewedPaths().has(this.path()));
  /** A file with a comment being written stays open, where the comment shows. */
  protected readonly collapsed = computed(
    () => !this.draftHere() && this.viewedFiles.isCollapsed(this.path()),
  );
  /** Whether the section is near the screen, which mounts its editor. */
  protected readonly near = signal(false);

  protected readonly change = computed(() => this.files.changeOf(this.path()));
  protected readonly file = computed(() => this.files.loaded()[this.path()]);
  protected readonly name = computed(() => this.path().split('/').pop() ?? this.path());
  protected readonly directory = computed(() => {
    const path = this.path();
    return path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
  });
  protected readonly revealed = computed(() => {
    const revealed = this.files.revealed();
    return revealed?.path === this.path() ? revealed : undefined;
  });
  protected readonly searchRequest = computed(() => {
    const request = this.files.searchRequest();
    return request.path === this.path() ? request.count : 0;
  });
  protected readonly estimatedHeight = computed(() => {
    const change = this.change();
    const lines = (change?.additions ?? 0) + (change?.deletions ?? 0) + ESTIMATED_CONTEXT_LINES;
    return Math.min(lines, ESTIMATED_MAXIMUM_LINES) * ESTIMATED_LINE_HEIGHT;
  });

  /** Whether the comment being written is about this file. */
  protected readonly draftHere = computed(() => this.comments.draft()?.path === this.path());
  private readonly composer = viewChild('composer', { read: ElementRef });
  protected readonly inlineSlot = computed<InlineSlot | undefined>(() => {
    const draft = this.comments.draft();
    const element = this.composer()?.nativeElement;
    return draft && element && draft.path === this.path()
      ? { side: draft.lines.side, line: draft.lines.end, element }
      : undefined;
  });

  protected readonly annotations = computed<LineAnnotation[]>(() => {
    const path = this.path();
    const comments = this.comments
      .comments()
      .filter((comment) => comment.path === path)
      .map((comment) => ({
        side: comment.side,
        line: comment.end,
        label: this.i18n.t('You'),
        text: comment.text,
        tone: 'comment',
      }));
    const findings = this.triage.findingsOf(path).map((finding) => ({
      side: 'current' as const,
      line: finding.line,
      label: this.i18n.t(SEVERITY_LABELS[finding.severity] ?? 'Question'),
      text: finding.title,
      tone: finding.severity,
    }));
    return [...comments, ...findings];
  });

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
    const destroyRef = inject(DestroyRef);
    afterNextRender(() => {
      if (!this.continuous()) {
        this.near.set(true);
        return;
      }
      const observer = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) {
            this.near.set(true);
            observer.disconnect();
          }
        },
        { rootMargin: MOUNT_MARGIN },
      );
      observer.observe(host);
      destroyRef.onDestroy(() => observer.disconnect());
    });
    effect(() => {
      if (this.near()) {
        this.files.want(this.path());
      }
    });
    // A file asked for, by the list or a finding, is mounted at once.
    effect(() => {
      if (this.files.revealed()?.path === this.path() || this.searchRequest() > 0) {
        this.near.set(true);
      }
    });
  }

  protected toggleCollapsed(): void {
    this.viewedFiles.setCollapsed(this.path(), !this.collapsed());
  }

  protected toggleViewed(): void {
    this.viewedFiles.toggle(this.path());
    this.viewedChange.emit(this.viewed());
  }

  protected comment(lines: ChosenLines): void {
    this.comments.startDraft(this.path(), lines);
  }
}
