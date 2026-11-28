import { Component, ElementRef, computed, inject, input, model, signal } from '@angular/core';
import { Icon } from './icon';

/** An option of a select menu; its label is shown as given. */
export interface SelectMenuOption<Value> {
  value: Value;
  label: string;
}

/**
 * A drop-down list drawn in HTML rather than by the system, so it follows
 * the theme: a button showing the choice, and the options under it.
 */
@Component({
  selector: 'app-select-menu',
  imports: [Icon],
  host: {
    '(document:mousedown)': 'closeOnOutsideClick($event)',
    '(keydown)': 'onKeydown($event)',
  },
  template: `
    <button
      type="button"
      class="trigger"
      aria-haspopup="listbox"
      [attr.aria-expanded]="open()"
      [attr.aria-label]="label()"
      [disabled]="disabled()"
      (click)="toggle()"
    >
      <span class="current">{{ selected()?.label ?? '' }}</span>
      <app-icon name="chevronDown" [size]="12" />
    </button>
    @if (open()) {
      <ul class="options" role="listbox" [attr.aria-label]="label()">
        @for (option of options(); track option.value; let position = $index) {
          <li
            role="option"
            [attr.aria-selected]="option.value === value()"
            [class.highlighted]="position === highlighted()"
            (mouseenter)="highlighted.set(position)"
            (click)="choose(option.value)"
          >
            <span class="check">
              @if (option.value === value()) {
                <app-icon name="check" [size]="12" />
              }
            </span>
            {{ option.label }}
          </li>
        }
      </ul>
    }
  `,
  styles: `
    :host {
      position: relative;
      display: inline-block;
      width: 200px;
      flex: none;
    }
    .trigger {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-3);
      width: 100%;
      height: 28px;
      padding: 0 var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-field);
      color: var(--color-text);
      font: inherit;
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .trigger:hover:not(:disabled),
    .trigger[aria-expanded='true'] {
      border-color: var(--color-border-strong);
    }
    .trigger:disabled {
      opacity: 0.5;
      cursor: default;
    }
    .current {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .options {
      position: absolute;
      z-index: 10;
      top: calc(100% + 4px);
      left: 0;
      right: 0;
      max-height: 240px;
      margin: 0;
      padding: var(--space-2);
      overflow-y: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-raised);
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2) var(--space-3);
      border-radius: var(--radius-sm);
      color: var(--color-text);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    li.highlighted {
      background: var(--color-hover);
    }
    li[aria-selected='true'] {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .check {
      display: inline-flex;
      width: 12px;
      color: var(--color-accent);
    }
  `,
})
export class SelectMenu<Value> {
  readonly options = input.required<SelectMenuOption<Value>[]>();
  readonly value = model.required<Value>();
  /** The name of the list, for assistive technology. */
  readonly label = input('');
  readonly disabled = input(false);

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly open = signal(false);
  protected readonly highlighted = signal(0);
  protected readonly selected = computed(() =>
    this.options().find((option) => option.value === this.value()),
  );

  protected toggle(): void {
    if (this.open()) {
      this.open.set(false);
      return;
    }
    this.highlighted.set(Math.max(0, this.options().indexOf(this.selected()!)));
    this.open.set(true);
  }

  protected choose(value: Value): void {
    this.value.set(value);
    this.open.set(false);
  }

  protected closeOnOutsideClick(event: MouseEvent): void {
    if (this.open() && !this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }

  protected onKeydown(event: KeyboardEvent): void {
    const count = this.options().length;
    if (!this.open()) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
        event.preventDefault();
        this.toggle();
      }
      return;
    }
    switch (event.key) {
      case 'ArrowDown':
        this.highlighted.update((position) => (position + 1) % count);
        break;
      case 'ArrowUp':
        this.highlighted.update((position) => (position - 1 + count) % count);
        break;
      case 'Enter':
      case ' ':
        this.choose(this.options()[this.highlighted()].value);
        break;
      case 'Escape':
        // Closes the list, not the settings dialog around it.
        event.stopPropagation();
        this.open.set(false);
        break;
      default:
        return;
    }
    event.preventDefault();
  }
}
