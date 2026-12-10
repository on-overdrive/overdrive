import { Component, computed, input, output, signal } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FindingCard } from './finding-card';
import { SEVERITY_ICONS, SEVERITY_LABELS, countBySeverity, sortFindings } from './review-looks';

/** The findings of an analysis, sorted by type, with a filter for each type. */
@Component({
  selector: 'app-finding-list',
  imports: [TranslatePipe, Icon, FindingCard],
  template: `
    @if (counts().length > 1) {
      <div class="filters" role="radiogroup" [attr.aria-label]="'Filter the findings' | t">
        <button
          type="button"
          role="radio"
          [attr.aria-checked]="shown() === ''"
          (click)="shown.set('')"
        >
          {{ 'All' | t }} <span class="count">{{ findings().length }}</span>
        </button>
        @for (entry of counts(); track entry.severity) {
          <button
            type="button"
            role="radio"
            [attr.data-severity]="entry.severity"
            [attr.aria-checked]="shown() === entry.severity"
            (click)="shown.set(entry.severity)"
          >
            <app-icon [name]="icons[entry.severity] ?? 'question'" [size]="12" />
            {{ labels[entry.severity] ?? 'Question' | t }}
            <span class="count">{{ entry.count }}</span>
          </button>
        }
      </div>
    }
    @for (finding of visible(); track $index) {
      <app-finding-card
        [finding]="finding"
        [stale]="stalePaths().has(finding.path)"
        (visited)="visited.emit(finding)"
        (adopted)="adopted.emit(finding)"
      />
    } @empty {
      <p class="hint">{{ 'Nothing stood out.' | t }}</p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
    }
    .filters {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
    }
    .filters button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: 24px;
      padding: 0 var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: 999px;
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      cursor: pointer;
    }
    .filters button:hover {
      color: var(--color-text-strong);
    }
    .filters button[aria-checked='true'] {
      border-color: var(--color-border-strong);
      background: var(--color-active);
      color: var(--color-text-strong);
    }
    .filters [data-severity='bug'] app-icon {
      color: var(--color-danger);
    }
    .filters [data-severity='risk'] app-icon {
      color: var(--color-warning);
    }
    .filters [data-severity='question'] app-icon,
    .filters [data-severity='suggestion'] app-icon {
      color: var(--color-info);
    }
    .count {
      color: var(--color-text-subtle);
      font-variant-numeric: tabular-nums;
    }
    .hint {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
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
