import { Component, computed, inject } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { FindingList } from './finding-list';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { ReviewTriageStore } from './review-triage-store';

/** Asks an agent where to look first, then shows its summary and findings. */
@Component({
  selector: 'app-triage-panel',
  imports: [TranslatePipe, Icon, FindingList],
  template: `
    @if (!triage.triage()) {
      <div class="intro">
        <span class="badge" [class.busy]="triage.pending()">
          <app-icon name="sparkle" [size]="16" />
        </span>
        @if (triage.pending()) {
          <h3>{{ '{agent} reads the changes…' | t: { agent: triage.agentName() } }}</h3>
          <p>{{ 'This takes a minute or two.' | t }}</p>
          <button type="button" class="button ghost small" (click)="triage.cancel()">
            {{ 'Cancel' | t }}
          </button>
        } @else {
          <h3>{{ 'Where to look first' | t }}</h3>
          <p>
            {{
              '{agent} sorts the files, sums the changes up and flags the risky lines.'
                | t: { agent: triage.agentName() }
            }}
          </p>
          <button
            type="button"
            class="button primary run"
            [disabled]="changes.againstBase().length === 0"
            (click)="triage.run()"
          >
            <app-icon name="sparkle" [size]="14" />
            {{ 'Analyse the changes' | t }}
          </button>
          @if (changes.againstBase().length === 0) {
            <p class="hint">{{ 'No changes to analyse yet.' | t }}</p>
          }
        }
      </div>
    }
    @if (triage.error()) {
      <p class="error">{{ triage.error() }}</p>
    }
    @if (triage.triage(); as result) {
      <div class="toolbar">
        @if (triage.pending()) {
          <span class="status">
            <span class="spinner"></span>
            {{ '{agent} reads the changes…' | t: { agent: triage.agentName() } }}
          </span>
          <button type="button" class="button ghost small" (click)="triage.cancel()">
            <app-icon name="close" [size]="12" />
            {{ 'Cancel' | t }}
          </button>
        } @else {
          <span class="status">
            <app-icon name="clock" [size]="12" />
            {{ 'Analysed at {when}' | t: { when: analysedWhen() } }}
          </span>
          <button
            type="button"
            class="button ghost small"
            [disabled]="changes.againstBase().length === 0"
            (click)="triage.run()"
          >
            <app-icon name="refresh" [size]="12" />
            {{ 'Analyse again' | t }}
          </button>
        }
      </div>
      @if (triage.stale() && !triage.pending()) {
        <p class="stale">
          <app-icon name="warning" [size]="14" />
          <span>
            {{
              (triage.changedPaths().size === 1
                ? '1 file changed since this analysis: its findings may be outdated.'
                : '{count} files changed since this analysis: their findings may be outdated.'
              ) | t: { count: triage.changedPaths().size }
            }}
          </span>
        </p>
      }
      @if (result.summary) {
        <p class="summary">{{ result.summary }}</p>
      }
      <app-finding-list
        [findings]="result.findings ?? []"
        [stalePaths]="triage.changedPaths()"
        (visited)="visit($event)"
        (adopted)="adopt($event)"
      />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
      padding: var(--space-5) var(--space-4);
      overflow: auto;
    }
    .intro {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-7) var(--space-3) var(--space-5);
      text-align: center;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 36px;
      height: 36px;
      margin-bottom: var(--space-1);
      border-radius: 50%;
      background: var(--color-accent-soft);
      color: var(--color-accent);
    }
    .badge.busy {
      animation: pulse 1.4s ease-in-out infinite;
    }
    @keyframes pulse {
      50% {
        opacity: 0.45;
      }
    }
    h3 {
      margin: 0;
      color: var(--color-text-strong);
      font-size: var(--text-md);
      font-weight: 600;
    }
    .intro p {
      max-width: 220px;
      margin: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      line-height: 1.5;
    }
    .run {
      align-self: stretch;
      margin-top: var(--space-3);
    }
    .intro .hint,
    .hint {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .toolbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-2);
      min-height: 24px;
    }
    .status {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      min-width: 0;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .stale {
      display: flex;
      align-items: flex-start;
      gap: var(--space-3);
      margin: 0;
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-md);
      background: color-mix(in srgb, var(--color-warning) 12%, transparent);
      color: var(--color-warning);
      font-size: var(--text-xs);
      line-height: 1.5;
    }
    .stale app-icon {
      flex: none;
      margin-top: 1px;
    }
    .spinner {
      flex: none;
      width: 10px;
      height: 10px;
      border: 1.5px solid var(--color-border-strong);
      border-top-color: var(--color-text-muted);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
    .summary {
      margin: 0;
      color: var(--color-text);
      font-size: var(--text-sm);
      line-height: 1.65;
    }
    .error {
      margin: 0;
      color: var(--color-danger);
      font-size: var(--text-xs);
    }
  `,
})
export class TriagePanel {
  protected readonly triage = inject(ReviewTriageStore);
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly files = inject(ReviewFilesStore);
  private readonly comments = inject(ReviewCommentsStore);
  private readonly i18n = inject(I18nStore);

  /** When the analysis ran: its time today, its date and time before. */
  protected readonly analysedWhen = computed(() => {
    const analysedAt = this.triage.analysedAt();
    if (!analysedAt) {
      return '';
    }
    const date = new Date(analysedAt);
    const language = this.i18n.language();
    const time = date.toLocaleTimeString(language, { hour: '2-digit', minute: '2-digit' });
    if (date.toDateString() === new Date().toDateString()) {
      return time;
    }
    return `${date.toLocaleDateString(language, { day: 'numeric', month: 'short' })} ${time}`;
  });

  protected visit(finding: Finding): void {
    this.files.reveal(finding.path, 'current', finding.line);
  }

  protected adopt(finding: Finding): void {
    this.visit(finding);
    const lines = { side: 'current' as const, start: finding.line, end: finding.line };
    const text = [finding.title, finding.detail].filter(Boolean).join('\n');
    this.comments.startDraft(finding.path, { ...lines, text: this.lineText(finding) }, text);
  }

  /** The line of the worktree a finding points at, from the diff. */
  private lineText(finding: Finding): string {
    const change = this.changes.againstBase().find((candidate) => candidate.path === finding.path);
    const line = change?.hunks
      ?.flatMap((hunk) => hunk.lines ?? [])
      .find((candidate) => candidate.newNumber === finding.line);
    return line?.content ?? '';
  }
}
