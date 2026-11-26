import { Component, computed, input } from '@angular/core';
import type { FileChange } from '@backend/domain';

/** "4 files · +120 −32" above a diff. */
@Component({
  selector: 'app-diff-summary',
  template: `
    <span>{{ changes().length }} file{{ changes().length === 1 ? '' : 's' }}</span>
    <span class="additions">+{{ additions() }}</span>
    <span class="deletions">−{{ deletions() }}</span>
  `,
  styles: `
    :host {
      display: inline-flex;
      gap: var(--space-4);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .additions {
      color: var(--color-diff-addition-strong);
    }
    .deletions {
      color: var(--color-diff-deletion-strong);
    }
  `,
})
export class DiffSummary {
  readonly changes = input.required<FileChange[]>();
  protected readonly additions = computed(() =>
    this.changes().reduce((sum, change) => sum + change.additions, 0),
  );
  protected readonly deletions = computed(() =>
    this.changes().reduce((sum, change) => sum + change.deletions, 0),
  );
}
