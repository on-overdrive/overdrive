import { Component, computed, input, output } from '@angular/core';
import type { Finding } from '@backend/features/codereview';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SEVERITY_ICONS, SEVERITY_LABELS } from './review-looks';

/** A point the triage found, which the user can visit or turn into a comment. */
@Component({
  selector: 'app-finding-card',
  imports: [TranslatePipe, Icon],
  host: { '[class.stale]': 'stale()' },
  template: `
    <div class="heading">
      <span class="severity" [attr.data-severity]="finding().severity">
        <app-icon [name]="icon()" [size]="12" />
        {{ severityLabel() | t }}
      </span>
      @if (stale()) {
        <span class="stale-badge" [title]="'The file changed since this analysis.' | t">
          {{ 'Stale' | t }}
        </span>
      }
    </div>
    <p class="title">{{ finding().title }}</p>
    <span class="location monospace" [title]="location()">{{ location() }}</span>
    @if (finding().detail) {
      <p class="detail">{{ finding().detail }}</p>
    }
    <div class="actions">
      <button type="button" class="action" (click)="visited.emit()">
        <app-icon name="locate" [size]="13" />
        {{ 'Show the line' | t }}
      </button>
      <button type="button" class="action" (click)="adopted.emit()">
        <app-icon name="comment" [size]="13" />
        {{ 'Comment on it' | t }}
      </button>
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
    }
    :host(.stale) {
      border-style: dashed;
    }
    :host(.stale) .title,
    :host(.stale) .detail {
      opacity: 0.7;
    }
    .heading {
      display: flex;
      align-items: center;
      gap: var(--space-3);
    }
    .severity {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      padding: 1px var(--space-3);
      border-radius: 999px;
      background: color-mix(in srgb, var(--color-info) 14%, transparent);
      color: var(--color-info);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .severity[data-severity='bug'] {
      background: color-mix(in srgb, var(--color-danger) 14%, transparent);
      color: var(--color-danger);
    }
    .severity[data-severity='risk'] {
      background: color-mix(in srgb, var(--color-warning) 14%, transparent);
      color: var(--color-warning);
    }
    .stale-badge {
      padding: 1px var(--space-3);
      border: 1px solid var(--color-border-strong);
      border-radius: 999px;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .title {
      margin: var(--space-1) 0 0;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 500;
      line-height: 1.45;
    }
    .location {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .detail {
      margin: var(--space-1) 0 0;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      line-height: 1.6;
      white-space: pre-wrap;
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
      margin-top: var(--space-2);
    }
    .action {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: 26px;
      padding: 0 var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      cursor: pointer;
    }
    .action:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
  `,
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
