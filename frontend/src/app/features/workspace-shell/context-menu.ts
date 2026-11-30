import { Component, computed, inject } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const WINDOW_MARGIN_PIXELS = 8;

/** The open context menu; a click outside or Escape closes it. */
@Component({
  selector: 'app-context-menu',
  imports: [TranslatePipe, Icon],
  template: `
    @if (store.menu(); as menu) {
      <div
        class="backdrop"
        (click)="store.close()"
        (contextmenu)="$event.preventDefault(); store.close()"
      ></div>
      <div
        class="menu"
        role="menu"
        [style.left.px]="position().x"
        [style.--menu-x]="position().x + 'px'"
        [style.top.px]="position().y"
      >
        @for (item of menu.items; track $index) {
          @if (item.label) {
            <button
              type="button"
              role="menuitem"
              [disabled]="item.disabled"
              [class.danger]="item.tone === 'danger'"
              (click)="choose(item)"
            >
              <span class="icon">
                @if (item.icon) {
                  <app-icon [name]="item.icon" [size]="15" />
                }
              </span>
              <span class="label">{{ item.label | t }}</span>
              @if (item.hint) {
                <span class="hint" [title]="item.hint | t">{{ item.hint | t }}</span>
              }
            </button>
          } @else {
            <hr />
          }
        }
      </div>
    }
  `,
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  styleUrl: './context-menu.css',
})
export class ContextMenu {
  protected readonly store = inject(ContextMenuStore);

  /** Keeps the menu inside the window. */
  protected readonly position = computed(() => {
    const menu = this.store.menu();
    if (!menu) {
      return { x: 0, y: 0 };
    }
    const estimatedHeight = menu.items.length * 30;
    return {
      x: menu.x,
      y: Math.max(
        WINDOW_MARGIN_PIXELS,
        Math.min(menu.y, window.innerHeight - estimatedHeight - WINDOW_MARGIN_PIXELS),
      ),
    };
  });

  /** Escape closes the menu alone, not the dialog it opened from. */
  protected closeOnEscape(event: Event): void {
    if (this.store.menu()) {
      event.preventDefault();
      this.store.close();
    }
  }

  protected choose(item: MenuItem): void {
    this.store.close();
    item.run?.();
  }
}
