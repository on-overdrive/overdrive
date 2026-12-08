import { Component, ElementRef, effect, inject, input, output } from '@angular/core';
import { Icon, type IconName } from '@shared/icon';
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
  template: `
    <div class="list" role="listbox" [attr.aria-label]="title() | t">
      <p class="title">{{ title() | t }}</p>
      @for (suggestion of suggestions(); track suggestion.key; let index = $index) {
        <button
          type="button"
          role="option"
          class="item"
          [class.active]="index === active()"
          [attr.aria-selected]="index === active()"
          (mousedown)="$event.preventDefault()"
          (mouseenter)="hovered.emit(index)"
          (click)="chosen.emit(suggestion)"
        >
          <app-icon [name]="suggestion.icon" [size]="14" />
          <span class="label">{{ suggestion.label }}</span>
          @if (suggestion.detail) {
            <span class="detail">{{ suggestion.detail }}</span>
          }
          <span class="hint">{{ suggestion.hint | t }}</span>
        </button>
      } @empty {
        <p class="empty">{{ (loading() ? 'Loading…' : 'Nothing matches') | t }}</p>
      }
    </div>
  `,
  styles: `
    .list {
      max-height: 300px;
      padding: var(--space-2);
      overflow-y: auto;
      border: 1px solid var(--color-border);
      border-radius: 12px;
      background: var(--color-surface);
      box-shadow: 0 12px 32px rgb(0 0 0 / 0.35);
    }
    .title,
    .empty {
      margin: 0;
      padding: var(--space-2) var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .title {
      font-weight: 600;
      text-transform: uppercase;
    }
    .item {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      min-width: 0;
      padding: var(--space-3);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }
    .item.active {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .label {
      flex: none;
      color: var(--color-text-strong);
      font-family: var(--font-mono);
    }
    .detail {
      overflow: hidden;
      color: var(--color-text-subtle);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .hint {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text-subtle);
      text-align: right;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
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
