import {
  Component,
  type ElementRef,
  computed,
  effect,
  inject,
  linkedSignal,
  viewChild,
} from '@angular/core';
import { ContextMenuStore, type MenuItem, type OpenMenu } from '@core/dialogs/context-menu-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const WINDOW_MARGIN_PIXELS = 8;
const ITEM_HEIGHT_PIXELS = 30;
const SEARCH_HEIGHT_PIXELS = 40;
const FILTERS_HEIGHT_PIXELS = 34;

/**
 * The open context menu; a click outside or Escape closes it. A menu with a
 * search field filters its items as the user types, and the arrows and Enter
 * choose among them.
 */
@Component({
  selector: 'app-context-menu',
  imports: [TranslatePipe, Icon],
  templateUrl: './context-menu.html',
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  styleUrl: './context-menu.css',
})
export class ContextMenu {
  protected readonly store = inject(ContextMenuStore);
  private readonly searchField = viewChild<ElementRef<HTMLInputElement>>('search');

  /** What the user typed in the search field; empty for each new menu. */
  protected readonly query = linkedSignal({ source: this.store.menu, computation: () => '' });
  /** The group the filters keep, undefined for every item; reset for each new menu. */
  protected readonly group = linkedSignal<OpenMenu | undefined, string | undefined>({
    source: this.store.menu,
    computation: () => undefined,
  });

  /** The items of the chosen group, without a separator left at an end or doubled. */
  private readonly filteredItems = computed<MenuItem[]>(() => {
    const items = this.store.menu()?.items ?? [];
    const group = this.group();
    if (group === undefined) {
      return items;
    }
    const kept = items.filter((item) => !item.label || !item.group || item.group === group);
    return kept.filter(
      (item, index) =>
        item.label || (index > 0 && index < kept.length - 1 && kept[index + 1]?.label),
    );
  });

  /** The items whose label or hint holds every word typed, without separators. */
  protected readonly visibleItems = computed<MenuItem[]>(() => {
    const items = this.filteredItems();
    const words = this.query().toLowerCase().split(/\s+/).filter(Boolean);
    if (words.length === 0) {
      return items;
    }
    return items.filter((item) => {
      const text = `${item.label ?? ''} ${item.hint ?? ''}`.toLowerCase();
      return item.label && words.every((word) => text.includes(word));
    });
  });

  /** The items the keyboard can choose. */
  private readonly choices = computed(() =>
    this.visibleItems().filter((item) => item.label && !item.disabled),
  );

  /** The choice the arrows point at, the first one after each keystroke. */
  private readonly activeIndex = linkedSignal({ source: this.choices, computation: () => 0 });
  protected readonly activeItem = computed(() =>
    this.store.menu()?.searchPlaceholder ? this.choices()[this.activeIndex()] : undefined,
  );

  /** Keeps the menu inside the window. */
  protected readonly position = computed(() => {
    const menu = this.store.menu();
    if (!menu) {
      return { x: 0, y: 0 };
    }
    const estimatedHeight =
      menu.items.length * ITEM_HEIGHT_PIXELS +
      (menu.searchPlaceholder ? SEARCH_HEIGHT_PIXELS : 0) +
      (menu.filters?.length ? FILTERS_HEIGHT_PIXELS : 0);
    return {
      x: menu.x,
      y: Math.max(
        WINDOW_MARGIN_PIXELS,
        Math.min(menu.y, window.innerHeight - estimatedHeight - WINDOW_MARGIN_PIXELS),
      ),
    };
  });

  constructor() {
    // The search field takes the keyboard as soon as the menu opens.
    effect(() => this.searchField()?.nativeElement.focus());
  }

  /** Escape closes the menu alone, not the dialog it opened from. */
  protected closeOnEscape(event: Event): void {
    if (this.store.menu()) {
      event.preventDefault();
      this.store.close();
    }
  }

  protected navigate(event: KeyboardEvent): void {
    const count = this.choices().length;
    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault();
        if (count > 0) {
          this.activeIndex.update((index) => (index + 1) % count);
        }
        break;
      case 'ArrowUp':
        event.preventDefault();
        if (count > 0) {
          this.activeIndex.update((index) => (index - 1 + count) % count);
        }
        break;
      case 'Enter': {
        event.preventDefault();
        const item = this.activeItem();
        if (item) {
          this.choose(item);
        }
        break;
      }
    }
  }

  protected choose(item: MenuItem): void {
    this.store.close();
    item.run?.();
  }
}
