import { Component, computed, input, output } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SEVERITY_LABELS } from './review-looks';

/** A point the triage found, which the user can visit or turn into a comment. */
@Component({
  selector: 'app-finding-card',
  imports: [TranslatePipe],
  template: `
    <button type="button" class="visit" (click)="visited.emit()">
      <span class="severity" [attr.data-severity]="finding().severity">
        {{ severityLabel() | t }}
      </span>
      <span class="title">{{ finding().title }}</span>
      <span class="location monospace">{{ location() }}</span>
    </button>
    @if (finding().detail) {
      <p class="detail">{{ finding().detail }}</p>
    }
    <button type="button" class="adopt" (click)="adopted.emit()">
      {{ 'Comment on it' | t }}
    </button>
  `,
  styles: `
    :host {
      display: grid;
      gap: var(--space-1);
      padding: var(--space-2);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
    }
    .visit {
      display: grid;
      gap: 2px;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-strong);
      text-align: start;
      cursor: pointer;
    }
    .severity {
      font-size: var(--text-xs);
      font-weight: 600;
      color: var(--color-info);
    }
    .severity[data-severity='bug'] {
      color: var(--color-danger);
    }
    .severity[data-severity='risk'] {
      color: var(--color-warning);
    }
    .title {
      font-size: var(--text-sm);
    }
    .location {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .detail {
      margin: 0;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      white-space: pre-wrap;
    }
    .adopt {
      justify-self: start;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-xs);
      cursor: pointer;
    }
  `,
})
export class FindingCard {
  readonly finding = input.required<Finding>();
  readonly visited = output<void>();
  readonly adopted = output<void>();

  protected readonly severityLabel = computed(
    () => SEVERITY_LABELS[this.finding().severity] ?? 'Question',
  );
  protected readonly location = computed(() => {
    const finding = this.finding();
    return finding.line > 0 ? `${finding.path}:${finding.line}` : finding.path;
  });
}
