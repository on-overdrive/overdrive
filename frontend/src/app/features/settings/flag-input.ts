import {
  Component,
  computed,
  input,
  model,
  signal,
  viewChild,
  type ElementRef,
} from '@angular/core';
import type { Flag } from '@backend/features/agents';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const MAXIMUM_SUGGESTIONS = 8;

/** The word under the caret, and where it starts. */
interface Token {
  text: string;
  start: number;
  end: number;
}

/**
 * A command line of flags; the flags of the agent are suggested as soon as a
 * word starts with a dash. Tab or Enter completes, arrows move.
 */
@Component({
  selector: 'app-flag-input',
  imports: [TranslatePipe],
  template: `
    <input
      #field
      class="text-input monospace"
      spellcheck="false"
      autocomplete="off"
      role="combobox"
      aria-autocomplete="list"
      [attr.aria-expanded]="suggestions().length > 0"
      [attr.aria-label]="label()"
      [placeholder]="placeholder()"
      [value]="value()"
      (input)="edit($any($event.target))"
      (click)="follow($any($event.target))"
      (keyup.arrowleft)="follow($any($event.target))"
      (keyup.arrowright)="follow($any($event.target))"
      (keydown)="navigate($event)"
      (blur)="token.set(undefined)"
    />
    @if (suggestions().length > 0) {
      <ul role="listbox">
        @for (flag of suggestions(); track flag.name; let index = $index) {
          <li
            role="option"
            [attr.aria-selected]="index === highlighted()"
            (mousedown)="$event.preventDefault(); complete(flag)"
            (mouseenter)="highlighted.set(index)"
          >
            <span class="name monospace">{{ flag.name }}</span>
            @if (flag.value) {
              <span class="value monospace">{{ flag.value }}</span>
            }
            <span class="description">{{ flag.description | t }}</span>
          </li>
        }
      </ul>
    }
  `,
  styleUrl: './flag-input.css',
})
export class FlagInput {
  readonly flags = input<Flag[]>([]);
  readonly value = model('');
  readonly label = input('Extra flags');
  readonly placeholder = input('');

  private readonly field = viewChild.required<ElementRef<HTMLInputElement>>('field');
  protected readonly token = signal<Token | undefined>(undefined);
  protected readonly highlighted = signal(0);

  protected readonly suggestions = computed(() => {
    const token = this.token();
    if (!token || !token.text.startsWith('-')) {
      return [];
    }
    const used = new Set(this.value().split(/\s+/));
    return this.flags()
      .filter((flag) => flag.name.startsWith(token.text) && flag.name !== token.text)
      .filter((flag) => !used.has(flag.name))
      .slice(0, MAXIMUM_SUGGESTIONS);
  });

  protected edit(field: HTMLInputElement): void {
    this.value.set(field.value);
    this.follow(field);
  }

  /** Finds the word under the caret, to suggest flags for it. */
  protected follow(field: HTMLInputElement): void {
    const caret = field.selectionStart ?? field.value.length;
    const before = field.value.slice(0, caret);
    const start = before.search(/\S+$/);
    if (start < 0) {
      this.token.set(undefined);
      return;
    }
    const after = field.value.slice(caret).search(/\s/);
    const end = after < 0 ? field.value.length : caret + after;
    this.token.set({ text: field.value.slice(start, end), start, end });
    this.highlighted.set(0);
  }

  protected navigate(event: KeyboardEvent): void {
    const suggestions = this.suggestions();
    if (suggestions.length === 0) {
      return;
    }
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      const step = event.key === 'ArrowDown' ? 1 : -1;
      this.highlighted.update((index) => (index + step + suggestions.length) % suggestions.length);
    } else if (event.key === 'Enter' || event.key === 'Tab') {
      event.preventDefault();
      this.complete(suggestions[this.highlighted()]);
    } else if (event.key === 'Escape') {
      // Closes the suggestions, not the settings around them.
      event.preventDefault();
      this.token.set(undefined);
    }
  }

  /** Replaces the word under the caret with the flag, then a space. */
  protected complete(flag: Flag): void {
    const token = this.token();
    if (!token) {
      return;
    }
    const current = this.value();
    const completed = `${current.slice(0, token.start)}${flag.name} ${current.slice(token.end).trimStart()}`;
    const caret = token.start + flag.name.length + 1;
    this.value.set(completed);
    this.token.set(undefined);
    const field = this.field().nativeElement;
    field.value = completed;
    field.setSelectionRange(caret, caret);
    field.focus();
  }
}
