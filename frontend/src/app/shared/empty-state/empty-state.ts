import { Component, input } from '@angular/core';
import { Icon, type IconName } from '../icon/icon';
import { TranslatePipe } from '../i18n/translate-pipe';

/** Centered message shown when a list or an area has nothing to show. */
@Component({
  selector: 'app-empty-state',
  imports: [TranslatePipe, Icon],
  // The title input would otherwise stay on the element as a tooltip.
  host: { '[attr.title]': 'null' },
  template: `
    @if (icon(); as name) {
      <app-icon [name]="name" [size]="28" />
    }
    <p class="title">{{ title() | t }}</p>
    @if (description()) {
      <p class="description">{{ description() | t }}</p>
    }
    <ng-content />
  `,
  styleUrl: './empty-state.css',
})
export class EmptyState {
  readonly title = input.required<string>();
  readonly description = input('');
  readonly icon = input<IconName | undefined>(undefined);
}
