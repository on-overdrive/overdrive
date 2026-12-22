import { Component, computed, inject, input } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { formatBytes } from '@shared/inline-markdown';
import { WorktreeSizesStore } from './worktree-sizes-store';

/** What a workspace weighs on disk, such as 1.2 GB; nothing until it is measured. */
@Component({
  selector: 'app-worktree-size',
  imports: [TranslatePipe],
  template: `
    @if (size(); as size) {
      <span [title]="'Size on disk' | t">{{ size }}</span>
    }
  `,
  styles: `
    :host {
      flex: none;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
    }
    :host(:empty) {
      display: none;
    }
  `,
})
export class WorktreeSize {
  readonly path = input.required<string>();
  private readonly sizes = inject(WorktreeSizesStore);
  protected readonly size = computed(() => {
    const bytes = this.sizes.ofPath(this.path());
    return bytes === undefined ? '' : formatBytes(bytes);
  });
}
