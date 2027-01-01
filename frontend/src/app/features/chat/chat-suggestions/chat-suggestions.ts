import { Component, ElementRef, effect, inject, input, output } from '@angular/core';
import { Icon, type IconName } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A choice of the completion list. */
export interface Suggestion {
  key: string;
  icon: IconName;
  label: string;
  /** Shown faint after the label, such as an argument or a folder. */
  detail: string;
  /** Shown on the right, such as a description. */
  hint: string;
  /** Replaces the / or @ and what follows it. */
  insert: string;
  /** Keeps completing after the choice, as inside a folder. */
  continues: boolean;
}

/** The completions of a / command or an @ file, above the composer. */
@Component({
  selector: 'app-chat-suggestions',
  imports: [Icon, TranslatePipe],
  templateUrl: './chat-suggestions.html',
  styleUrl: './chat-suggestions.css',
})
export class ChatSuggestions {
  readonly title = input('');
  readonly suggestions = input.required<Suggestion[]>();
  readonly active = input(0);
  readonly loading = input(false);
  readonly chosen = output<Suggestion>();
  readonly hovered = output<number>();

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    // The active choice stays in view while the arrows move through a long list.
    effect(() => {
      const index = this.active();
      this.suggestions();
      requestAnimationFrame(() =>
        host.nativeElement.querySelectorAll('.item')[index]?.scrollIntoView({ block: 'nearest' }),
      );
    });
  }
}
