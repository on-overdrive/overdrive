import { Component, inject } from '@angular/core';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { Icon } from '@shared/icon';

/** The status bar items the enabled plugins add. */
@Component({
  selector: 'app-plugin-status-items',
  imports: [Icon],
  template: `
    @for (item of plugins.statusBarItems(); track item.key) {
      <button
        type="button"
        class="item"
        [attr.data-plugin-item]="item.key"
        [attr.title]="item.tooltip"
        (click)="item.run()"
      >
        @if (item.icon) {
          <app-icon [name]="item.icon" [size]="13" />
        }
        {{ item.title }}
      </button>
    }
  `,
  styles: `
    :host {
      display: contents;
    }
    .item {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: var(--status-item-height);
      padding: 0 var(--space-4);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      line-height: 1;
      white-space: nowrap;
      cursor: pointer;
    }
    .item:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
  `,
})
export class PluginStatusItems {
  protected readonly plugins = inject(PluginInterfaceStore);
}
