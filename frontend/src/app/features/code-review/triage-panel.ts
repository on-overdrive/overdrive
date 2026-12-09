import { Component, inject } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { FindingCard } from './finding-card';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { ReviewTriageStore } from './review-triage-store';

/** Asks an agent where to look first, then shows its summary and findings. */
@Component({
  selector: 'app-triage-panel',
  imports: [TranslatePipe, Icon, FindingCard],
  template: `
    @if (triage.pending()) {
      <p class="note">
        {{ '{agent} reads the changes…' | t: { agent: triage.agentName() } }}
      </p>
      <button type="button" class="button" (click)="triage.cancel()">{{ 'Cancel' | t }}</button>
    } @else {
      @if (!triage.triage()) {
        <p class="note">
          {{
            'Ask {agent} which changes deserve your attention: it sorts the files, sums the changes up and points at risky lines.'
              | t: { agent: triage.agentName() }
          }}
        </p>
      }
      <button
        type="button"
        class="button"
        [class.primary]="!triage.triage()"
        [disabled]="changes.againstBase().length === 0"
        (click)="triage.run()"
      >
        <app-icon name="sparkle" [size]="14" />
        {{ (triage.triage() ? 'Analyse again' : 'Analyse the changes') | t }}
      </button>
    }
    @if (triage.error()) {
      <p class="error">{{ triage.error() }}</p>
    }
    @if (triage.triage(); as result) {
      @if (triage.stale()) {
        <p class="stale">{{ 'The changes moved since this analysis.' | t }}</p>
      }
      @if (result.summary) {
        <p class="summary">{{ result.summary }}</p>
      }
      @for (finding of result.findings; track $index) {
        <app-finding-card
          [finding]="finding"
          (visited)="visit(finding)"
          (adopted)="adopt(finding)"
        />
      } @empty {
        <p class="note">{{ 'Nothing stood out.' | t }}</p>
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      padding: var(--space-3);
      overflow: auto;
    }
    .button {
      align-self: flex-start;
    }
    .note,
    .summary {
      margin: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      line-height: 1.5;
    }
    .summary {
      color: var(--color-text);
    }
    .stale,
    .error {
      margin: 0;
      font-size: var(--text-xs);
    }
    .stale {
      color: var(--color-warning);
    }
    .error {
      color: var(--color-danger);
    }
  `,
})
export class TriagePanel {
  protected readonly triage = inject(ReviewTriageStore);
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly files = inject(ReviewFilesStore);
  private readonly comments = inject(ReviewCommentsStore);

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
