import { Component, computed, inject } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FindingList } from '../finding-list/finding-list';
import { ReviewCommentsStore } from '../review-comments-store';
import { ReviewFilesStore } from '../review-files-store';
import { ReviewTriageStore } from '../review-triage-store';

/** Asks an agent where to look first, then shows its summary and findings. */
@Component({
  selector: 'app-triage-panel',
  imports: [TranslatePipe, Icon, FindingList],
  templateUrl: './triage-panel.html',
  styleUrl: './triage-panel.css',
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
