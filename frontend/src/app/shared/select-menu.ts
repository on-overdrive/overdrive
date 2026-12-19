import { Component, ElementRef, computed, inject, input, model, signal } from '@angular/core';
import { Icon } from './icon';

/** An option of a select menu; its label is shown as given. */
export interface SelectMenuOption<Value> {
  value: Value;
  label: string;
  /** Shown, but cannot be chosen. */
  disabled?: boolean;
}

/**
 * The next option that can be chosen, going down (1) or up (-1) and around
 * the list; the position itself when there is none.
 */
export function nextEnabled<Value>(
  options: readonly SelectMenuOption<Value>[],
  position: number,
  step: 1 | -1,
): number {
  for (let offset = 1; offset <= options.length; offset++) {
    const candidate = (position + step * offset + options.length * offset) % options.length;
    if (!options[candidate].disabled) {
      return candidate;
    }
  }
  return position;
}

/** Space kept between the list and the edge of the window, in pixels. */
const WINDOW_MARGIN = 8;
/** Space between the button and the list, in pixels. */
const LIST_GAP = 4;
/** The tallest the list grows, in pixels. */
const LIST_MAXIMUM_HEIGHT = 240;
/** About the height of an option, and the padding around them, in pixels. */
const OPTION_HEIGHT = 26;
const LIST_PADDING = 8;

/** Where the list shows: under the button, or over it when there is more room above. */
export interface ListPlacement {
  left: number;
  width: number;
  /** Distance from the top of the window; set when the list opens downwards. */
  top?: number;
  /** Distance from the bottom of the window; set when the list opens upwards. */
  bottom?: number;
  maxHeight: number;
}

/**
 * Places a list of a wanted height next to a button inside a window: under it
 * when it fits, else over it when there is more room there, else under it
 * shortened to what is left. It never leaves the window.
 */
export function placeList(
  button: { left: number; top: number; bottom: number; width: number },
  window: { width: number; height: number },
  wantedHeight: number,
): ListPlacement {
  const below = window.height - button.bottom - LIST_GAP - WINDOW_MARGIN;
  const above = button.top - LIST_GAP - WINDOW_MARGIN;
  const width = Math.min(button.width, window.width - 2 * WINDOW_MARGIN);
  const left = Math.max(WINDOW_MARGIN, Math.min(button.left, window.width - WINDOW_MARGIN - width));
  if (wantedHeight <= below || below >= above) {
    return { left, width, top: button.bottom + LIST_GAP, maxHeight: Math.max(below, 0) };
  }
  return {
    left,
    width,
    bottom: window.height - button.top + LIST_GAP,
    maxHeight: Math.max(above, 0),
  };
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
    '(window:resize)': 'open.set(false)',
    '(document:scroll)': 'closeOnScroll($event)',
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
      <ul
        class="options"
        role="listbox"
        [attr.aria-label]="label()"
        [style.left.px]="placement().left"
        [style.width.px]="placement().width"
        [style.top.px]="placement().top ?? null"
        [style.bottom.px]="placement().bottom ?? null"
        [style.max-height.px]="placement().maxHeight"
      >
        @for (option of options(); track option.value; let position = $index) {
          <li
            role="option"
            [attr.aria-selected]="option.value === value()"
            [attr.aria-disabled]="option.disabled ? true : null"
            [class.highlighted]="position === highlighted()"
            (mouseenter)="highlight(position)"
            (click)="choose(option)"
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
      position: fixed;
      z-index: 140;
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
    li[aria-disabled='true'] {
      opacity: 0.5;
      cursor: default;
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
  protected readonly placement = signal<ListPlacement>({ left: 0, width: 0, maxHeight: 0 });
  protected readonly selected = computed(() =>
    this.options().find((option) => option.value === this.value()),
  );

  protected toggle(): void {
    if (this.open()) {
      this.open.set(false);
      return;
    }
    this.highlighted.set(Math.max(0, this.options().indexOf(this.selected()!)));
    const button = this.host.nativeElement.getBoundingClientRect();
    this.placement.set(
      placeList(
        button,
        { width: window.innerWidth, height: window.innerHeight },
        Math.min(LIST_MAXIMUM_HEIGHT, this.options().length * OPTION_HEIGHT + LIST_PADDING),
      ),
    );
    this.open.set(true);
  }

  protected choose(option: SelectMenuOption<Value>): void {
    if (option.disabled) {
      return;
    }
    this.value.set(option.value);
    this.open.set(false);
  }

  /** The list stays where it opened: a scroll of the page behind closes it, not one inside it. */
  protected closeOnScroll(event: Event): void {
    if (this.open() && !this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }

  protected highlight(position: number): void {
    if (!this.options()[position].disabled) {
      this.highlighted.set(position);
    }
  }

  protected closeOnOutsideClick(event: MouseEvent): void {
    if (this.open() && !this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }

  protected onKeydown(event: KeyboardEvent): void {
    if (!this.open()) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
        event.preventDefault();
        this.toggle();
      }
      return;
    }
    switch (event.key) {
      case 'ArrowDown':
        this.highlighted.update((position) => nextEnabled(this.options(), position, 1));
        break;
      case 'ArrowUp':
        this.highlighted.update((position) => nextEnabled(this.options(), position, -1));
        break;
      case 'Enter':
      case ' ':
        this.choose(this.options()[this.highlighted()]);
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
