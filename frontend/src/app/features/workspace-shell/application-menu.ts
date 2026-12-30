import { computed, effect, inject, Injectable } from '@angular/core';
import type { MenuCommandChosenEvent } from '@backend/domain';
import { Service as ApplicationMenuService, type Item } from '@backend/features/applicationmenu';
import { inDesktopHost, onMacOS } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { I18nStore } from '@shared/i18n/i18n-store';
import { APPLICATION_MENUS, type MenuEntry } from './application-menu-layout';

/**
 * Keeps the menu bar of macOS in step with the commands: their shortcuts, the
 * language, and whether they are available.
 */
@Injectable({ providedIn: 'root' })
export class ApplicationMenu {
  private readonly registry = inject(CommandRegistry);
  private readonly i18n = inject(I18nStore);

  /** The menus as the backend draws them. */
  readonly menus = computed<Item[]>(
    () =>
      APPLICATION_MENUS.map((menu) => ({
        ...this.item(menu.label),
        role: menu.role ?? '',
        items: menu.entries.flatMap((entry) => this.entry(entry)),
      })) as Item[],
    // The commands change more often than what the menus show of them.
    { equal: (first, second) => JSON.stringify(first) === JSON.stringify(second) },
  );

  constructor() {
    if (!inDesktopHost() || !onMacOS()) {
      return;
    }
    effect(() => void ApplicationMenuService.Show(this.menus()));
    onRuntimeEvent<MenuCommandChosenEvent>('menu:command-chosen', (event) =>
      this.registry.run(event.command),
    );
  }

  private entry(entry: MenuEntry): Item[] {
    if ('role' in entry) {
      return [{ ...this.item(entry.label), role: entry.role } as Item];
    }
    const command = this.registry
      .commands()
      .find((candidate) => candidate.identifier === entry.command);
    const enabled = command?.available?.() ?? true;
    if (!command || (entry.optional && !enabled)) {
      return [];
    }
    return [
      {
        ...this.item(command.title),
        command: command.identifier,
        shortcut: command.shortcut ?? '',
        enabled,
      } as Item,
    ];
  }

  private item(label: string) {
    return {
      label: label && this.i18n.t(label),
      role: '',
      command: '',
      shortcut: '',
      enabled: true,
      items: [],
    };
  }
}
