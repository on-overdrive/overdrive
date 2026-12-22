import { Component, ElementRef, computed, input, model, signal, viewChild } from '@angular/core';
import { TranslatePipe } from '../i18n/translate-pipe';

/** A suggestion of a combobox. */
export interface ComboboxOption {
  value: string;
  /** A short note shown after the value, such as "remote". */
  detail?: string;
  /** Other words that find the option, such as the name people give it. */
  keywords?: string;
}

const MAXIMUM_VISIBLE_OPTIONS = 50;
const LIST_GAP_PIXELS = 4;

/** The options whose value or keywords hold every word typed. */
export function matchingOptions(options: ComboboxOption[], query: string): ComboboxOption[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  return options.filter((option) => {
    const text = `${option.value} ${option.keywords ?? ''}`.toLowerCase();
    return words.every((word) => text.includes(word));
  });
}

/**
 * A text field with a list of suggestions, filtered as the user types; any
 * other text is accepted too. It replaces native selects and datalists, which
 * look foreign in the application.
 */
@Component({
  selector: 'app-combobox',
  imports: [TranslatePipe],
  templateUrl: './combobox.html',
  styleUrl: './combobox.css',
})
export class Combobox {
  readonly options = input.required<ComboboxOption[]>();
  readonly value = model.required<string>();
  readonly label = input('');
  readonly placeholder = input('');
  readonly monospace = input(false);

  private readonly field = viewChild.required<ElementRef<HTMLInputElement>>('field');
  protected readonly open = signal(false);
  /** What the user typed since the list opened; the whole list shows before. */
  private readonly query = signal('');
  protected readonly highlighted = signal(-1);
  protected readonly position = signal({ left: 0, top: 0, width: 0 });

  protected readonly visible = computed(() =>
    matchingOptions(this.options(), this.query()).slice(0, MAXIMUM_VISIBLE_OPTIONS),
  );

  /** Sets the focus on the field. */
  focus(): void {
    this.field().nativeElement.focus();
  }

  protected show(): void {
    // The list is fixed so the scrolling dialog content does not clip it.
    const bounds = this.field().nativeElement.getBoundingClientRect();
    this.position.set({
      left: bounds.left,
      top: bounds.bottom + LIST_GAP_PIXELS,
      width: bounds.width,
    });
    this.query.set('');
    this.highlighted.set(this.visible().findIndex((option) => option.value === this.value()));
    this.open.set(true);
  }

  protected type(text: string): void {
    this.value.set(text);
    if (!this.open()) {
      this.show();
    }
    this.query.set(text);
    // A value typed in full wins over a longer one listed before it.
    const exact = this.visible().findIndex((option) => option.value === text.trim());
    this.highlighted.set(exact >= 0 ? exact : this.visible().length > 0 ? 0 : -1);
  }

  protected choose(option: ComboboxOption): void {
    this.value.set(option.value);
    this.open.set(false);
  }

  protected navigate(event: KeyboardEvent): void {
    const count = this.visible().length;
    switch (event.key) {
      case 'ArrowDown':
      case 'ArrowUp': {
        event.preventDefault();
        if (!this.open()) {
          this.show();
          return;
        }
        const step = event.key === 'ArrowDown' ? 1 : -1;
        this.highlighted.set((this.highlighted() + step + count) % Math.max(count, 1));
        return;
      }
      case 'Enter': {
        const option = this.visible()[this.highlighted()];
        if (this.open() && option) {
          event.preventDefault();
          this.choose(option);
        }
        return;
      }
      case 'Escape':
        if (this.open()) {
          // Closes the list, not the dialog around it.
          event.stopPropagation();
          this.open.set(false);
        }
        return;
    }
  }
}
