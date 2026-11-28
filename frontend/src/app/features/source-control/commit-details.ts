import { DatePipe } from '@angular/common';
import { Component, computed, effect, input, signal } from '@angular/core';
import {
  Service as SourceControlService,
  type CommitDetails as Details,
} from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const SHORT_HASH_LENGTH = 7;
const LANE_WIDTH = 12;
const LANE_COLORS = ['var(--color-accent)', '#6b9ff0', '#e5a23a', '#c678dd', '#e06c75', '#56b6c2'];

/** The expanded card of a commit: message, author, date, references and files. */
@Component({
  selector: 'app-commit-details',
  imports: [TranslatePipe, DatePipe],
  template: `
    <div class="lanes" [style.width.px]="lanes() * laneWidth" aria-hidden="true">
      @for (lane of continuingLanes(); track lane) {
        <span
          [style.left.px]="lane * laneWidth + laneWidth / 2 - 1"
          [style.background]="colorOf(lane)"
        ></span>
      }
    </div>
    <div class="card">
      @if (details(); as details) {
        @if (body()) {
          <p class="body">{{ body() }}</p>
        }
        <dl>
          <dt>{{ 'Author' | t }}</dt>
          <dd>
            {{ details.author }} <span class="muted">&lt;{{ details.authorEmail }}&gt;</span>
          </dd>
          <dt>{{ 'Date' | t }}</dt>
          <dd>{{ details.timestamp * 1000 | date: 'EEE d MMM y, HH:mm' }}</dd>
          <dt>{{ 'Commit' | t }}</dt>
          <dd class="monospace">{{ details.hash }}</dd>
          @if ((details.parents ?? []).length > 0) {
            <dt>{{ ((details.parents ?? []).length > 1 ? 'Parents' : 'Parent') | t }}</dt>
            <dd class="monospace">
              @for (parent of details.parents; track parent) {
                <span>{{ parent.slice(0, shortHashLength) }} </span>
              }
            </dd>
          }
          @if ((details.references ?? []).length > 0) {
            <dt>{{ 'Refs' | t }}</dt>
            <dd class="references">
              @for (reference of details.references; track reference.name) {
                <span class="reference" [attr.data-kind]="reference.kind">{{
                  reference.name
                }}</span>
              }
            </dd>
          }
        </dl>
        <div class="files-heading">
          {{ (details.files ?? []).length }} file{{ (details.files ?? []).length === 1 ? '' : 's' }}
          <span class="additions">+{{ additions() }}</span>
          <span class="deletions">−{{ deletions() }}</span>
        </div>
        <ul class="files">
          @for (file of details.files; track file.path) {
            <li [title]="file.previousPath ? file.previousPath + ' → ' + file.path : file.path">
              <span class="status" [attr.data-status]="file.status">{{ file.status }}</span>
              <span class="name">{{ nameOf(file.path) }}</span>
              <span class="directory">{{ directoryOf(file.path) }}</span>
              @if (file.binary) {
                <span class="counts muted">{{ 'binary' | t }}</span>
              } @else {
                <span class="counts">
                  <span class="additions">+{{ file.additions }}</span>
                  <span class="deletions">−{{ file.deletions }}</span>
                </span>
              }
            </li>
          }
        </ul>
      } @else if (failure()) {
        <p class="failure">{{ failure() }}</p>
      } @else {
        <p class="muted">{{ 'Loading…' | t }}</p>
      }
    </div>
  `,
  styleUrl: './commit-details.css',
})
export class CommitDetails {
  readonly worktreePath = input.required<string>();
  readonly hash = input.required<string>();
  /** Lanes of the graph, and those whose line runs past the card. */
  readonly lanes = input.required<number>();
  readonly continuingLanes = input.required<number[]>();

  protected readonly laneWidth = LANE_WIDTH;
  protected readonly shortHashLength = SHORT_HASH_LENGTH;
  protected readonly details = signal<Details | undefined>(undefined);
  protected readonly failure = signal('');
  /** The message without its subject, which the row already shows. */
  protected readonly body = computed(() => {
    const message = this.details()?.message ?? '';
    const newline = message.indexOf('\n');
    return newline < 0 ? '' : message.slice(newline + 1).trim();
  });
  protected readonly additions = computed(() =>
    (this.details()?.files ?? []).reduce((sum, file) => sum + file.additions, 0),
  );
  protected readonly deletions = computed(() =>
    (this.details()?.files ?? []).reduce((sum, file) => sum + file.deletions, 0),
  );

  constructor() {
    effect(() => void this.load(this.worktreePath(), this.hash()));
  }

  protected colorOf(lane: number): string {
    return LANE_COLORS[lane % LANE_COLORS.length];
  }

  protected nameOf(path: string): string {
    return path.split('/').pop() ?? path;
  }

  protected directoryOf(path: string): string {
    return path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
  }

  private async load(worktreePath: string, hash: string): Promise<void> {
    this.details.set(undefined);
    this.failure.set('');
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.details.set(await SourceControlService.CommitDetails(worktreePath, hash));
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}
