import { Component, computed, inject } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FindingList } from './finding-list';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { SonarIssuesStore } from './sonar-issues-store';
import { openExternalUrl } from '@core/runtime/external-link';

/** The issues Sonar found on the branch, to visit, comment on or send to the agent. */
@Component({
  selector: 'app-sonar-panel',
  imports: [TranslatePipe, Icon, IconButton, FindingList],
  template: `
    @if (sonar.issues(); as issues) {
      @if (issues.projectKey === '') {
        <p class="hint">
          {{ 'No Sonar project found for this project: set its key in the settings' | t }}
        </p>
      } @else {
        <div class="heading">
          <span class="count">
            {{
              (sonar.count() === 1 ? '1 open issue' : '{count} open issues')
                | t: { count: sonar.count() }
            }}
          </span>
          <app-icon-button
            icon="refresh"
            label="Read the issues again"
            [size]="14"
            [disabled]="sonar.loading()"
            (pressed)="sonar.load()"
          />
          @if (issues.url) {
            <app-icon-button
              icon="external"
              label="Open in Sonar"
              [size]="14"
              (pressed)="open(issues.url)"
            />
          }
        </div>
        @if (sonar.count() > sonar.listed()) {
          <p class="hint">
            {{ 'Only the first {count} are listed' | t: { count: sonar.listed() } }}
          </p>
        }
        @if (sonar.listed() > 0) {
          <button
            type="button"
            class="button small"
            [disabled]="!canSend() || sonar.sending()"
            [title]="canSend() ? '' : ('Start an agent in this task first' | t)"
            (click)="sonar.send()"
          >
            <app-icon name="agent" [size]="13" />
            {{ 'Send them to the agent' | t }}
          </button>
        }
        <app-finding-list
          [findings]="sonar.findings()"
          (visited)="visit($event)"
          (adopted)="adopt($event)"
        />
      }
    } @else if (sonar.loading()) {
      <p class="hint">{{ 'Reading the issues…' | t }}</p>
    }
    @if (sonar.failure(); as failure) {
      <p class="failure">
        <app-icon name="warning" [size]="13" />
        {{ failure }}
      </p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      padding: var(--space-5) var(--space-4);
      overflow-y: auto;
    }
    .heading {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    .count {
      flex: 1;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 600;
    }
    .button {
      align-self: flex-start;
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
    .hint {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .failure {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      margin: 0;
      color: var(--color-danger);
      font-size: var(--text-xs);
    }
  `,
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
