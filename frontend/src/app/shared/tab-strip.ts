import { Component, input, model } from '@angular/core';
import { Icon, type IconName } from './icon';

/** A tab of a tab strip. */
export interface TabDefinition {
  identifier: string;
  label: string;
  icon?: IconName;
  count?: number;
}

/** A row of tabs; the selected tab is a two-way binding. */
@Component({
  selector: 'app-tab-strip',
  imports: [Icon],
  template: `
    <div role="tablist">
      @for (tab of tabs(); track tab.identifier) {
        <button
          type="button"
          role="tab"
          [attr.aria-selected]="tab.identifier === selected()"
          (click)="selected.set(tab.identifier)"
        >
          @if (tab.icon) {
            <app-icon [name]="tab.icon" [size]="14" />
          }
          {{ tab.label }}
          @if (tab.count) {
            <span class="count">{{ tab.count }}</span>
          }
        </button>
      }
    </div>
  `,
  styles: `
    [role='tablist'] {
      display: flex;
      gap: var(--space-2);
      padding: 0 var(--space-4);
      border-bottom: 1px solid var(--color-border);
    }
    button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      height: 34px;
      padding: 0 var(--space-4);
      border: none;
      border-bottom: 2px solid transparent;
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      font-weight: 500;
      cursor: pointer;
    }
    button:hover {
      color: var(--color-text-strong);
    }
    button[aria-selected='true'] {
      border-bottom-color: var(--color-accent);
      color: var(--color-text-strong);
    }
    .count {
      padding: 0 5px;
      border-radius: 8px;
      background: var(--color-active);
      font-size: var(--text-xs);
    }
  `,
})
export class TabStrip {
  readonly tabs = input.required<TabDefinition[]>();
  readonly selected = model.required<string>();
}
