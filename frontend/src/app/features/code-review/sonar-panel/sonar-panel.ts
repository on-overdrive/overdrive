import { Component, computed, inject } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FindingList } from '../finding-list/finding-list';
import { ReviewCommentsStore } from '../review-comments-store';
import { ReviewFilesStore } from '../review-files-store';
import { SonarIssuesStore } from '../sonar-issues-store';
import { openExternalUrl } from '@core/runtime/external-link';

/** The issues Sonar found on the branch, to visit, comment on or send to the agent. */
@Component({
  selector: 'app-sonar-panel',
  imports: [TranslatePipe, Icon, IconButton, FindingList],
  templateUrl: './sonar-panel.html',
  styleUrl: './sonar-panel.css',
})
export class SonarPanel {
  protected readonly sonar = inject(SonarIssuesStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly files = inject(ReviewFilesStore);
  private readonly comments = inject(ReviewCommentsStore);
  protected readonly canSend = computed(() => this.comments.agentTerminalId() !== '');

  protected open(address: string): void {
    void openExternalUrl(address);
  }

  protected visit(finding: Finding): void {
    this.files.reveal(finding.path, 'current', finding.line);
  }

  protected adopt(finding: Finding): void {
    this.visit(finding);
    const lines = { side: 'current' as const, start: finding.line, end: finding.line };
    const text = [finding.title, finding.detail].filter(Boolean).join('\n');
    this.comments.startDraft(finding.path, { ...lines, text: this.lineText(finding) }, text);
  }

  /** The line of the worktree an issue points at, from the diff. */
  private lineText(finding: Finding): string {
    const change = this.changes.againstBase().find((candidate) => candidate.path === finding.path);
    const line = change?.hunks
      ?.flatMap((hunk) => hunk.lines ?? [])
      .find((candidate) => candidate.newNumber === finding.line);
    return line?.content ?? '';
  }
}
