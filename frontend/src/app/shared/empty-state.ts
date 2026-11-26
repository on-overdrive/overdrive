import { Component, input } from '@angular/core';
import { Icon, type IconName } from './icon';

/** Centered message shown when a list or an area has nothing to show. */
@Component({
  selector: 'app-empty-state',
  imports: [Icon],
  template: `
    @if (icon(); as name) {
      <app-icon [name]="name" [size]="28" />
    }
    <p class="title">{{ title() }}</p>
    @if (description()) {
      <p class="description">{{ description() }}</p>
    }
    <ng-content />
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: var(--space-4);
      height: 100%;
      padding: var(--space-7);
      color: var(--color-text-subtle);
      text-align: center;
    }
    .title {
      margin: 0;
      color: var(--color-text-strong);
      font-size: var(--text-md);
      font-weight: 600;
    }
    .description {
      max-width: 360px;
      margin: 0;
      color: var(--color-text-muted);
    }
  `,
})
export class EmptyState {
  readonly title = input.required<string>();
  readonly description = input('');
  readonly icon = input<IconName | undefined>(undefined);
}
