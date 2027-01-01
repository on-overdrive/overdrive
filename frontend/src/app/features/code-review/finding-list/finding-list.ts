import { Component, computed, input, output, signal } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FindingCard } from '../finding-card/finding-card';
import { SEVERITY_ICONS, SEVERITY_LABELS, countBySeverity, sortFindings } from '../review-looks';

/** The findings of an analysis, sorted by type, with a filter for each type. */
@Component({
  selector: 'app-finding-list',
  imports: [TranslatePipe, Icon, FindingCard],
  templateUrl: './finding-list.html',
  styleUrl: './finding-list.css',
})
export class FindingList {
  readonly findings = input.required<Finding[]>();
  /** The files changed since the analysis, whose findings may be outdated. */
  readonly stalePaths = input<ReadonlySet<string>>(new Set());
  readonly visited = output<Finding>();
  readonly adopted = output<Finding>();

  protected readonly icons = SEVERITY_ICONS;
  protected readonly labels = SEVERITY_LABELS;
  /** The severity shown, empty for all of them. */
  protected readonly shown = signal('');
  protected readonly counts = computed(() => countBySeverity(this.findings()));
  protected readonly visible = computed(() => {
    const shown = this.shown();
    const sorted = sortFindings(this.findings());
    return shown && this.counts().some((entry) => entry.severity === shown)
      ? sorted.filter((finding) => finding.severity === shown)
      : sorted;
  });
}
