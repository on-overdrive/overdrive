import { inject, Injectable, signal } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import {
  Service as PluginsService,
  type Action,
  type UserInterface,
} from '@backend/features/plugins';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { isIconName, type IconName } from '@shared/icon';

/** Prefix of the commands plugins add, which plugin actions cannot run. */
const PLUGIN_COMMAND_PREFIX = 'plugin.';

/** Attribute marking the style elements a plugin added to the document. */
const PLUGIN_STYLE_ATTRIBUTE = 'data-plugin';

/** A status bar item a plugin added. */
export interface PluginStatusBarItem {
  key: string;
  title: string;
  tooltip: string;
  icon?: IconName;
  run: () => void;
}

/**
 * Applies what the enabled plugins change in the interface: their stylesheets
 * after the application's own, their commands in the palette and their items
 * in the status bar. Everything is reapplied when the plugins change.
 */
@Injectable({ providedIn: 'root' })
export class PluginInterfaceStore {
  private readonly commands = inject(CommandRegistry);
  readonly statusBarItems = signal<PluginStatusBarItem[]>([]);
  private unregisterCommands: () => void = () => undefined;

  constructor() {
    void this.refresh();
    onRuntimeEvent('plugins:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    this.apply((await PluginsService.UserInterface()) ?? []);
  }

  private apply(interfaces: UserInterface[]): void {
    applyStyles(interfaces);
    this.unregisterCommands();
    this.unregisterCommands = this.commands.register(
      ...interfaces.flatMap((plugin) =>
        (plugin.commands ?? []).map((action) => ({
          identifier: commandIdentifier(plugin, action),
          title: action.title,
          group: plugin.pluginName,
          icon: iconOf(action),
          shortcut: action.shortcut || undefined,
          run: () => this.run(action),
        })),
      ),
    );
    this.statusBarItems.set(
      interfaces.flatMap((plugin) =>
        (plugin.statusBarItems ?? []).map((action) => ({
          key: commandIdentifier(plugin, action),
          title: action.title,
          tooltip: action.tooltip || action.title,
          icon: iconOf(action),
          run: () => this.run(action),
        })),
      ),
    );
  }

  /** Opens the page of an action, or runs the application command it names. */
  private run(action: Action): void {
    if (action.url) {
      void Browser.OpenURL(action.url);
    } else if (action.command && !action.command.startsWith(PLUGIN_COMMAND_PREFIX)) {
      this.commands.run(action.command);
    }
  }
}

function commandIdentifier(plugin: UserInterface, action: Action): string {
  return `${PLUGIN_COMMAND_PREFIX}${plugin.pluginIdentifier}.${action.identifier}`;
}

function iconOf(action: Action): IconName | undefined {
  return action.icon && isIconName(action.icon) ? action.icon : undefined;
}

/** Replaces the plugin style elements, appended last so that they win. */
function applyStyles(interfaces: UserInterface[]): void {
  for (const element of document.head.querySelectorAll(`style[${PLUGIN_STYLE_ATTRIBUTE}]`)) {
    element.remove();
  }
  for (const plugin of interfaces) {
    for (const style of plugin.styles ?? []) {
      const element = document.createElement('style');
      element.setAttribute(PLUGIN_STYLE_ATTRIBUTE, plugin.pluginIdentifier);
      element.textContent = style;
      document.head.append(element);
    }
  }
}
