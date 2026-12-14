import { Component, input } from '@angular/core';
import type { Task } from '@backend/domain';

/** A file of a workspace, shown in a tab. */
@Component({
  selector: 'app-file-tab-view',
  template: `<span class="path">{{ filePath() }}</span>`,
  styles: `
    :host {
      flex: 1;
      min-width: 0;
      padding: var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
  `,
})
export class FileTabView {
  readonly task = input.required<Task>();
  readonly filePath = input.required<string>();
}
