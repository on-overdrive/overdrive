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
          [attr.aria-label]="tab.label"
          [title]="tab.label"
          (click)="selected.set(tab.identifier)"
        >
          @if (tab.icon) {
            <app-icon [name]="tab.icon" [size]="14" />
          }
          <span class="label" [class.optional]="tab.icon">{{ tab.label }}</span>
          @if (tab.count) {
            <span class="count">{{ tab.count }}</span>
          }
        </button>
      }
    </div>
  `,
  styles: `
    :host {
      display: block;
      container-type: inline-size;
    }
    [role='tablist'] {
      display: flex;
      gap: var(--space-2);
      padding: 0 var(--space-4);
      overflow-x: auto;
      border-bottom: 1px solid var(--color-border);
      scrollbar-width: none;
    }
    button {
      display: inline-flex;
      flex: none;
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
    /* A narrow strip keeps the icons; the labels show as tooltips. */
    @container (max-width: 400px) {
      .label.optional {
        display: none;
      }
      button {
        padding: 0 var(--space-3);
      }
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
