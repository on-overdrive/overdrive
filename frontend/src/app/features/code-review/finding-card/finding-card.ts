import { Component, computed, input, output } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SEVERITY_ICONS, SEVERITY_LABELS } from '../review-looks';

/** A point the triage found, which the user can visit or turn into a comment. */
@Component({
  selector: 'app-finding-card',
  imports: [TranslatePipe, Icon],
  host: { '[class.stale]': 'stale()' },
  templateUrl: './finding-card.html',
  styleUrl: './finding-card.css',
})
export class FindingCard {
  readonly finding = input.required<Finding>();
  /** The file changed since the analysis: the finding may be outdated. */
  readonly stale = input(false);
  readonly visited = output<void>();
  readonly adopted = output<void>();

  protected readonly severityLabel = computed(
    () => SEVERITY_LABELS[this.finding().severity] ?? 'Question',
  );
  protected readonly icon = computed(() => SEVERITY_ICONS[this.finding().severity] ?? 'question');
  protected readonly location = computed(() => {
    const finding = this.finding();
    return finding.line > 0 ? `${finding.path}:${finding.line}` : finding.path;
  });
}
